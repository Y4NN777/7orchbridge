package store

import (
	"context"
	"database/sql"
	"time"
)

const operationSchema = `
CREATE TABLE operations(
 id TEXT PRIMARY KEY, session TEXT NOT NULL REFERENCES sessions(id),
 mode TEXT NOT NULL, capability TEXT NOT NULL, digest TEXT NOT NULL, deadline INTEGER NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('dispatching','unknown','completed','failed')),
 result TEXT NOT NULL DEFAULT '', UNIQUE(session,mode,capability,digest));
CREATE TABLE operation_events(
 seq INTEGER PRIMARY KEY, operation TEXT NOT NULL REFERENCES operations(id),
 state TEXT NOT NULL, recorded TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP);
PRAGMA user_version=3;`

type Intent struct {
	ID, Session string
	Scope       Scope
	Deadline    int64
}
type Operation struct {
	Intent
	State, Result string
}

// BeginOperation consumes the exact scope and commits intent before dispatch.
// Only the caller receiving fresh=true may invoke the external runtime.
func (s *Store) BeginOperation(ctx context.Context, a Subject, in Intent) (op Operation, fresh bool, err error) {
	if !identifier.MatchString(in.ID) {
		return op, false, ErrDenied
	}
	err = s.transaction(ctx, func(tx *sql.Tx) error {
		if e := authorize(ctx, tx, a, in.Session, in.Scope); e != nil {
			return e
		}
		op.ID = in.ID
		e := tx.QueryRowContext(ctx, "SELECT session,mode,capability,digest,deadline,state,result FROM operation_status WHERE id=?", in.ID).Scan(&op.Session, &op.Scope.Mode, &op.Scope.Capability, &op.Scope.Digest, &op.Deadline, &op.State, &op.Result)
		if e == nil {
			if op.Intent != in {
				return ErrConflict
			}
			return nil
		}
		if e != sql.ErrNoRows {
			return e
		}
		var expiry int64
		if e = tx.QueryRowContext(ctx, "SELECT expires FROM grants JOIN sessions ON grants.id=sessions.grant_id WHERE sessions.id=?", in.Session).Scan(&expiry); e != nil {
			return e
		}
		if in.Deadline <= time.Now().Unix() || in.Deadline > expiry {
			return ErrDenied
		}
		// The immediate transaction leases the bound session to one intent
		// across both modes. A cancel request leaves the disposition dispatching.
		// Unknown effects quarantine the session even after a process restart.
		var busy bool
		if e = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM operations WHERE session=? AND state IN ('dispatching','unknown'))", in.Session).Scan(&busy); e != nil {
			return e
		}
		if busy {
			return ErrConflict
		}
		r, e := tx.ExecContext(ctx, "INSERT INTO operations(id,session,mode,capability,digest,deadline,state) VALUES(?,?,?,?,?,?,'dispatching') ON CONFLICT DO NOTHING", in.ID, in.Session, in.Scope.Mode, in.Scope.Capability, in.Scope.Digest, in.Deadline)
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return ErrConflict
		}
		op = Operation{Intent: in, State: "dispatching"}
		fresh = true
		_, e = tx.ExecContext(ctx, "INSERT INTO operation_events(operation,state) VALUES(?,'dispatching')", in.ID)
		return e
	})
	if err != nil {
		return Operation{}, false, err
	}
	return
}

// FinishOperation records evidence even if the originating grant was withdrawn.
// Authorization is rechecked separately before disclosing a result.
func (s *Store) FinishOperation(ctx context.Context, in Intent, state, digest string) error {
	if !(state == "completed" && inputDigest.MatchString(digest) || (state == "cancelled" || state == "unknown" || state == "failed") && digest == "") {
		return ErrDenied
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		// Keep the v3 execution disposition separate from the final event.
		disposition := state
		if state == "cancelled" {
			disposition = "failed"
		}
		r, e := tx.ExecContext(ctx, `UPDATE operations SET state=?,result=? WHERE id=? AND session=? AND mode=? AND capability=? AND digest=? AND deadline=? AND state='dispatching'
 AND (?!='cancelled' OR EXISTS (SELECT 1 FROM operation_status WHERE id=? AND state='cancel_requested'))`, disposition, digest, in.ID, in.Session, in.Scope.Mode, in.Scope.Capability, in.Scope.Digest, in.Deadline, state, in.ID)
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return ErrConflict
		}
		_, e = tx.ExecContext(ctx, "INSERT INTO operation_events(operation,state) VALUES(?,?)", in.ID, state)
		return e
	})
}

// The last event is authoritative. Keep v3 data and stable sequence numbers.
const controlSchema = `
CREATE INDEX operation_history ON operation_events(operation,seq);
CREATE VIEW operation_status AS SELECT id,session,mode,capability,digest,deadline,
 (SELECT state FROM operation_events WHERE operation=o.id ORDER BY seq DESC LIMIT 1) AS state,result
 FROM operations o;
PRAGMA user_version=4;`

type ControlAction int

const (
	Observe ControlAction = iota
	RequestCancel
	// RecoverOrphan requires the exclusive instance mutation lock.
	RecoverOrphan
)

func (s *Store) Control(ctx context.Context, a Subject, grant, id string, action ControlAction) (Operation, error) {
	var op Operation
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		e := tx.QueryRowContext(ctx, `SELECT o.id,o.session,o.mode,o.capability,o.digest,o.deadline,o.state,o.result
 FROM operation_status o JOIN sessions s ON o.session=s.id JOIN grants g ON g.id=s.grant_id
 WHERE `+liveSubject+" AND s.bound=1 AND g.id=? AND o.id=?", append(a.args(), grant, id)...).Scan(&op.ID, &op.Session, &op.Scope.Mode, &op.Scope.Capability, &op.Scope.Digest, &op.Deadline, &op.State, &op.Result)
		if e == sql.ErrNoRows {
			return ErrDenied
		}
		if e != nil {
			return e
		}
		switch action {
		case Observe:
			return nil
		case RequestCancel:
			if op.State != "dispatching" {
				return nil
			}
			op.State = "cancel_requested"
		case RecoverOrphan:
			if op.State != "dispatching" && op.State != "cancel_requested" {
				return nil
			}
			op.State = "unknown"
			if _, e = tx.ExecContext(ctx, "UPDATE operations SET state='unknown' WHERE id=?", id); e != nil {
				return e
			}
		default:
			return ErrDenied
		}
		_, e = tx.ExecContext(ctx, "INSERT INTO operation_events(operation,state) VALUES(?,?)", id, op.State)
		return e
	})
	if err != nil {
		return Operation{}, err
	}
	return op, nil
}
