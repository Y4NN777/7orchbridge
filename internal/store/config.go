// Package store journals administrative intent and observations on one host.
package store

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var ErrConflict = errors.New("conflict")

type Store struct{ db *sql.DB }
type Configuration struct {
	Version    int    `json:"version"`
	Instance   string `json:"instance"`
	Generation string `json:"generation"`
	Revision   int64  `json:"revision"`
	Desired    *bool  `json:"desired_chat_inherit_project"`
	Actual     *bool  `json:"persisted_chat_inherit_project"`
	Pending    bool   `json:"pending"`
	Drift      bool   `json:"drift"`
}

const schema = `
CREATE TABLE configurations (
 instance TEXT NOT NULL, generation TEXT NOT NULL, revision INTEGER NOT NULL CHECK(revision>0),
 desired INTEGER NOT NULL CHECK(desired IN(0,1)), actual INTEGER CHECK(actual IN(0,1)),
 pending INTEGER NOT NULL CHECK(pending IN(0,1)), PRIMARY KEY(instance,generation,revision));
CREATE TABLE events (
 seq INTEGER PRIMARY KEY, instance TEXT NOT NULL, generation TEXT NOT NULL, revision INTEGER NOT NULL,
 kind TEXT NOT NULL CHECK(kind IN ('intent','observation')), value INTEGER NOT NULL CHECK(value IN(0,1)),
 recorded TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
 FOREIGN KEY(instance,generation,revision) REFERENCES configurations(instance,generation,revision));
PRAGMA user_version=1;`

func Open(path string) (*Store, error) {
	absolute, e := filepath.Abs(path)
	if e != nil {
		return nil, e
	}
	u := url.URL{Scheme: "file", Path: absolute}
	db, e := sql.Open("sqlite", u.String()+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)&_txlock=immediate")
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	s := &Store{db}
	e = s.transaction(context.Background(), func(tx *sql.Tx) error {
		var version int
		if e := tx.QueryRow("PRAGMA user_version").Scan(&version); e != nil {
			return e
		}
		switch version {
		case 0:
			_, e := tx.Exec(schema + sessionSchema + operationSchema + controlSchema)
			return e
		case 1:
			_, e := tx.Exec(sessionSchema + operationSchema + controlSchema)
			return e
		case 2:
			_, e := tx.Exec(operationSchema + controlSchema)
			return e
		case 3:
			_, e := tx.Exec(controlSchema)
			return e
		case 4:
			return nil
		default:
			return errors.New("incompatible")
		}
	})
	if e != nil {
		db.Close()
		return nil, e
	}
	return s, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) transaction(ctx context.Context, f func(*sql.Tx) error) error {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = f(tx); e != nil {
		return e
	}
	return tx.Commit()
}

type reader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func current(ctx context.Context, db reader, id, gen string) (Configuration, error) {
	c := Configuration{Version: 1, Instance: id, Generation: gen}
	e := db.QueryRowContext(ctx, "SELECT revision,desired,actual,pending FROM configurations WHERE instance=? AND generation=? ORDER BY revision DESC LIMIT 1", id, gen).Scan(&c.Revision, &c.Desired, &c.Actual, &c.Pending)
	if e == sql.ErrNoRows {
		return c, nil
	}
	c.Drift = c.Actual != nil && c.Desired != nil && *c.Actual != *c.Desired
	return c, e
}
func (s *Store) Current(ctx context.Context, id, gen string) (Configuration, error) {
	return current(ctx, s.db, id, gen)
}
func (s *Store) BeginChange(ctx context.Context, id, gen string, expected int64, desired bool) (Configuration, error) {
	return s.record(ctx, id, gen, expected, desired, true)
}

// Observe records a fresh read. Only convergence releases an uncertain intent.
func (s *Store) Observe(ctx context.Context, id, gen string, expected int64, actual bool) (Configuration, error) {
	return s.record(ctx, id, gen, expected, actual, false)
}
func (s *Store) record(ctx context.Context, id, gen string, expected int64, value, write bool) (Configuration, error) {
	var result Configuration
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		c, e := current(ctx, tx, id, gen)
		if e != nil {
			return e
		}
		if c.Revision != expected || write && c.Pending {
			return ErrConflict
		}
		kind := "observation"
		if write {
			kind = "intent"
			expected++
			_, e = tx.ExecContext(ctx, "INSERT INTO configurations(instance,generation,revision,desired,pending) VALUES(?,?,?,?,1)", id, gen, expected, value)
		} else if expected == 0 {
			c.Actual = &value
			result = c
			return nil
		} else {
			_, e = tx.ExecContext(ctx, "UPDATE configurations SET actual=?, pending=pending AND desired<>? WHERE instance=? AND generation=? AND revision=?", value, value, id, gen, expected)
		}
		if e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, "INSERT INTO events(instance,generation,revision,kind,value) VALUES(?,?,?,?,?)", id, gen, expected, kind, value); e != nil {
			return e
		}
		result, e = current(ctx, tx, id, gen)
		return e
	})
	return result, e
}
