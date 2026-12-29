// Package application coordinates bridge requests and native observations.
package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/Y4NN777/7orchbridge/internal/store"
)

var ErrUnknown = errors.New("unknown")

type NativeContext interface {
	Context(ctx context.Context, instance, generation, session, binding string, expires int64, create bool) error
}
type SessionResult struct {
	Version int    `json:"version"`
	ID      string `json:"session"`
	Bound   bool   `json:"bound"`
	Expires int64  `json:"expires"`
}

// Session accepts only a subject established by the controller. Native
// handles alone do not grant access. Recovery always uses create=false.
func Session(ctx context.Context, db *store.Store, host NativeContext, a store.Subject, grant string, create bool) (SessionResult, error) {
	var zero SessionResult
	if create {
		if _, e := db.ReserveSession(ctx, a, grant); e != nil {
			return zero, e
		}
	}
	id, expires, bound, e := db.LookupSession(ctx, a, grant)
	if e != nil {
		return zero, e
	}
	data, e := json.Marshal([]any{"orchbridge.context.v1", a, grant, id, expires})
	if e != nil {
		return zero, e
	}
	digest := sha256.Sum256(data)
	if e = host.Context(ctx, a.Instance, a.Generation, id, hex.EncodeToString(digest[:]), expires, create); e != nil {
		return zero, ErrUnknown
	}
	if !bound {
		if e = db.ConfirmSession(ctx, a, id); e != nil {
			return zero, e
		}
	}
	current, until, confirmed, e := db.LookupSession(ctx, a, grant)
	if e != nil {
		return zero, e
	}
	if current != id || until != expires || !confirmed {
		return zero, ErrUnknown
	}
	return SessionResult{1, id, true, expires}, nil
}
