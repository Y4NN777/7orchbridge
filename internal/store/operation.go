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
		e := tx.QueryRowContext(ctx, "SELECT session,mode,capability,digest,deadline,state,result FROM operations WHERE id=?", in.ID).Scan(&op.Session, &op.Scope.Mode, &op.Scope.Capability, &op.Scope.Digest, &op.Deadline, &op.State, &op.Result)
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
	if !(state == "completed" && inputDigest.MatchString(digest) || (state == "unknown" || state == "failed") && digest == "") {
		return ErrDenied
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		r, e := tx.ExecContext(ctx, `UPDATE operations SET state=?,result=? WHERE id=? AND session=? AND mode=? AND capability=? AND digest=? AND deadline=? AND state='dispatching'`, state, digest, in.ID, in.Session, in.Scope.Mode, in.Scope.Capability, in.Scope.Digest, in.Deadline)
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
