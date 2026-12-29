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
	Delegation bool   `json:"delegation,omitempty"`
	Grant      string `json:"grant"`
	Agent      string `json:"agent"`
	Assignment string `json:"assignment"`
	Mission    string `json:"mission"`
	Revision   int64  `json:"revision"`
	Instance   string `json:"instance"`
	Generation string `json:"generation"`
	Version    int    `json:"version"`
	ID         string `json:"session"`
	Bound      bool   `json:"bound"`
	Expires    int64  `json:"expires"`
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
	if e = host.Context(ctx, a.Instance, a.Generation, id, binding(a, grant, id, expires), expires, create); e != nil {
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
	return SessionResult{Version: 1, ID: id, Bound: true, Expires: expires, Grant: grant, Agent: a.Agent, Assignment: a.Assignment, Mission: a.Mission, Revision: a.Revision, Instance: a.Instance, Generation: a.Generation}, nil
}

func binding(a store.Subject, grant, id string, expires int64) string {
	raw, _ := json.Marshal([]any{"orchbridge.context.v1", a, grant, id, expires})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
