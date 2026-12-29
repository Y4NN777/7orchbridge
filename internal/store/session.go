package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"regexp"
	"time"
)

const sessionSchema = `
CREATE TABLE grants(
 id TEXT PRIMARY KEY, agent TEXT NOT NULL, assignment TEXT NOT NULL, mission TEXT NOT NULL,
 revision INTEGER NOT NULL, instance TEXT NOT NULL, generation TEXT NOT NULL,
 expires INTEGER NOT NULL, revoked INTEGER NOT NULL DEFAULT 0);
CREATE TABLE scopes(
 grant_id TEXT REFERENCES grants(id), mode TEXT NOT NULL, capability TEXT NOT NULL, digest TEXT NOT NULL,
 PRIMARY KEY(grant_id,mode,capability,digest));
CREATE TABLE sessions(
 id TEXT PRIMARY KEY, grant_id TEXT NOT NULL UNIQUE REFERENCES grants(id),
 bound INTEGER NOT NULL DEFAULT 0 CHECK(bound IN(0,1)));
CREATE TABLE access_events(
 seq INTEGER PRIMARY KEY, grant_id TEXT NOT NULL REFERENCES grants(id),
 session_id TEXT REFERENCES sessions(id), kind TEXT NOT NULL, recorded TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP);
PRAGMA user_version=2;`

var ErrDenied = errors.New("unauthorized")
var identifier = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$")
var generationID = regexp.MustCompile("^[a-f0-9]{64}$")
var inputDigest = regexp.MustCompile("^sha256:[a-f0-9]{64}$")

// Subject is supplied by the authenticated orchestration boundary. It is
// never inferred from the worker's operation payload or from a session ID.
type Subject struct {
	Agent, Assignment, Mission string
	Revision                   int64
	Instance, Generation       string
}
type Scope struct{ Mode, Capability, Digest string }
type Grant struct {
	ID      string
	Subject Subject
	Expires time.Time
	Calls   []Scope
}

func (c Scope) valid() bool {
	return inputDigest.MatchString(c.Digest) && (c.Mode == "A" && c.Capability == "agent.delegate" || c.Mode == "B" && (c.Capability == "browser.capture" || c.Capability == "browser.open" || c.Capability == "browser.screenshot"))
}

func (s *Store) Issue(ctx context.Context, g Grant) error {
	a := g.Subject
	if !identifier.MatchString(g.ID) || !identifier.MatchString(a.Agent) || !identifier.MatchString(a.Mission) || !identifier.MatchString(a.Assignment) || !identifier.MatchString(a.Instance) || !generationID.MatchString(a.Generation) || a.Revision < 0 || len(g.Calls) == 0 || len(g.Calls) > 32 {
		return ErrDenied
	}
	seen := map[Scope]bool{}
	for _, call := range g.Calls {
		if !call.valid() || seen[call] {
			return ErrDenied
		}
		seen[call] = true
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if g.Expires.Unix() <= time.Now().Unix() {
			return ErrDenied
		}
		r, e := tx.ExecContext(ctx, "INSERT INTO grants(id,agent,assignment,mission,revision,instance,generation,expires) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING", g.ID, a.Agent, a.Assignment, a.Mission, a.Revision, a.Instance, a.Generation, g.Expires.Unix())
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return ErrConflict
		}
		for _, c := range g.Calls {
			if _, e = tx.ExecContext(ctx, "INSERT INTO scopes VALUES(?,?,?,?)", g.ID, c.Mode, c.Capability, c.Digest); e != nil {
				return e
			}
		}
		_, e = tx.ExecContext(ctx, "INSERT INTO access_events(grant_id,kind) VALUES(?,'issued')", g.ID)
		return e
	})
}

const liveSubject = "g.agent=? AND g.assignment=? AND g.mission=? AND g.revision=? AND g.instance=? AND g.generation=? AND g.revoked=0 AND g.expires>unixepoch()"

func (a Subject) args() []any {
	return []any{a.Agent, a.Assignment, a.Mission, a.Revision, a.Instance, a.Generation}
}

// ReserveSession commits a bridge-chosen identity before any native creation.
// A second reservation cannot cause another dispatch, even after restart.
func (s *Store) ReserveSession(ctx context.Context, a Subject, grant string) (string, error) {
	var raw [16]byte
	if _, e := rand.Read(raw[:]); e != nil {
		return "", e
	}
	id := hex.EncodeToString(raw[:])
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		var count int
		e := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM grants g WHERE "+liveSubject+" AND g.id=?", append(a.args(), grant)...).Scan(&count)
		if e != nil {
			return e
		}
		if count != 1 {
			return ErrDenied
		}
		r, e := tx.ExecContext(ctx, "INSERT INTO sessions(id,grant_id) VALUES(?,?) ON CONFLICT(grant_id) DO NOTHING", id, grant)
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return ErrConflict
		}
		_, e = tx.ExecContext(ctx, "INSERT INTO access_events(grant_id,session_id,kind) VALUES(?,?,'reserved')", grant, id)
		return e
	})
	if e != nil {
		return "", e
	}
	return id, nil
}

// ConfirmSession is for the controller after matching native evidence.
func (s *Store) ConfirmSession(ctx context.Context, a Subject, id string) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		var grant string
		e := tx.QueryRowContext(ctx, "UPDATE sessions SET bound=1 WHERE bound=0 AND grant_id IN (SELECT g.id FROM grants g WHERE "+liveSubject+") AND id=? RETURNING grant_id", append(a.args(), id)...).Scan(&grant)
		if e == sql.ErrNoRows {
			return ErrDenied
		}
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, "INSERT INTO access_events(grant_id,session_id,kind) VALUES(?,?,'bound')", grant, id)
		return e
	})
}

func (s *Store) Authorize(ctx context.Context, a Subject, id string, c Scope) error {
	return authorize(ctx, s.db, a, id, c)
}
func authorize(ctx context.Context, db reader, a Subject, id string, c Scope) error {
	if !c.valid() {
		return ErrDenied
	}
	var count int
	e := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM grants g JOIN sessions s ON g.id=s.grant_id
 JOIN scopes c ON c.grant_id=g.id WHERE `+liveSubject+` AND s.id=? AND s.bound=1
 AND c.mode=? AND c.capability=? AND c.digest=?`, append(a.args(), id, c.Mode, c.Capability, c.Digest)...).Scan(&count)
	if e != nil {
		return e
	}
	if count != 1 {
		return ErrDenied
	}
	return nil
}
func (s *Store) Revoke(ctx context.Context, id string) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		r, e := tx.ExecContext(ctx, "UPDATE grants SET revoked=1 WHERE id=? AND revoked=0", id)
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return ErrConflict
		}
		_, e = tx.ExecContext(ctx, "INSERT INTO access_events(grant_id,kind) VALUES(?,'revoked')", id)
		return e
	})
}

// LookupSession resolves a reservation by grant even if its original reply
// was lost. The authenticated subject must still match at observation time.
func (s *Store) LookupSession(ctx context.Context, a Subject, grant string) (string, int64, bool, error) {
	var id string
	var expires int64
	var bound bool
	e := s.db.QueryRowContext(ctx, "SELECT s.id,g.expires,s.bound FROM sessions s JOIN grants g ON g.id=s.grant_id WHERE "+liveSubject+" AND g.id=?", append(a.args(), grant)...).Scan(&id, &expires, &bound)
	if e == sql.ErrNoRows {
		e = ErrDenied
	}
	return id, expires, bound, e
}

// RevokeSubject also works before a context is created or while Docker is down.
func (s *Store) RevokeSubject(ctx context.Context, a Subject, grant string) error {
	var count int
	e := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM grants g WHERE "+liveSubject+" AND g.id=?", append(a.args(), grant)...).Scan(&count)
	if e != nil {
		return e
	}
	if count != 1 {
		return ErrDenied
	}
	return s.Revoke(ctx, grant)
}
