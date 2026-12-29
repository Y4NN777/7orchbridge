package store

import (
	"context"
	"database/sql"
)

type OperationEvent struct {
	Sequence  int64  `json:"sequence"`
	Operation string `json:"operation"`
	State     string `json:"state"`
	Recorded  string `json:"recorded_utc"`
}
type EventPage struct {
	Version int              `json:"version"`
	Session string           `json:"session"`
	Events  []OperationEvent `json:"events"`
	Cursor  int64            `json:"cursor"`
	More    bool             `json:"more"`
}

// OperationEvents reads a consistent slice under the live grant. Global
// sequence holes may belong to other sessions. A nonzero resume point must
// itself still exist in the same session or callers must resynchronize.
func (s *Store) OperationEvents(ctx context.Context, a Subject, grant string, after int64, limit int) (EventPage, error) {
	var page EventPage
	if after < 0 || limit < 1 || limit > 100 {
		return page, ErrDenied
	}
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		var session string
		e := tx.QueryRowContext(ctx, "SELECT s.id FROM sessions s JOIN grants g ON s.grant_id=g.id WHERE "+liveSubject+" AND s.bound=1 AND g.id=?", append(a.args(), grant)...).Scan(&session)
		if e == sql.ErrNoRows {
			return ErrDenied
		}
		if e != nil {
			return e
		}
		const source = " FROM operation_events e JOIN operations o ON o.id=e.operation WHERE o.session=? "
		if after != 0 {
			var n int
			if e = tx.QueryRowContext(ctx, "SELECT count(*)"+source+"AND e.seq=?", session, after).Scan(&n); e != nil {
				return e
			}
			if n != 1 {
				return ErrConflict
			}
		}
		rows, e := tx.QueryContext(ctx, "SELECT e.seq,e.operation,e.state,e.recorded"+source+"AND e.seq>? ORDER BY e.seq LIMIT ?", session, after, limit+1)
		if e != nil {
			return e
		}
		defer rows.Close()
		page = EventPage{Version: 1, Session: session, Cursor: after, Events: []OperationEvent{}}
		for rows.Next() {
			if len(page.Events) == limit {
				page.More = true
				break
			}
			var event OperationEvent
			if e = rows.Scan(&event.Sequence, &event.Operation, &event.State, &event.Recorded); e != nil {
				return e
			}
			page.Cursor = event.Sequence
			page.Events = append(page.Events, event)
		}
		return rows.Err()
	})
	if e != nil {
		return EventPage{}, e
	}
	return page, nil
}
