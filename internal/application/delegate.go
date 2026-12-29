package application

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"github.com/Y4NN777/7orchbridge/internal/domain"
	"github.com/Y4NN777/7orchbridge/internal/store"
)

type Delegator interface {
	Delegate(context.Context, string, string, domain.Delegation) ([]byte, error)
}

// Observation records what the native agent returned. Verification belongs
// to the orchestrator, even for a complete and digest-checked response.
type Observation struct {
	Receipt
	Response string `json:"response,omitempty"`
}

func DelegateScope(message string) store.Scope {
	raw, _ := json.Marshal(map[string]string{"message": message})
	return store.Scope{Mode: "A", Capability: "agent.delegate", Digest: digest(raw)}
}

func Delegate(ctx context.Context, db *store.Store, host Delegator, root string, a store.Subject, grant, session, op, message string, deadline int64) (Observation, error) {
	var zero Observation
	if !domain.ValidText(message, 4096) {
		return zero, store.ErrDenied
	}
	st, e := os.Lstat(root)
	if e != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return zero, ErrUnknown
	}
	id, expires, bound, e := db.LookupSession(ctx, a, grant)
	if e != nil || !bound || id != session {
		return zero, store.ErrDenied
	}
	in := store.Intent{ID: op, Session: id, Scope: DelegateScope(message), Deadline: deadline}
	record, fresh, e := db.BeginOperation(ctx, a, in)
	if e != nil {
		return zero, e
	}
	if fresh {
		req := domain.Delegation{Protocol: 1, Action: in.Scope.Capability, Operation: op, Session: id, Binding: binding(a, grant, id, expires), Expires: expires, Deadline: deadline, Message: message}
		data, err := host.Delegate(ctx, a.Instance, a.Generation, req)
		record.State = "unknown"
		if err == nil && time.Now().Unix() < deadline && domain.ValidText(string(data), 65536) {
			if hash, err := persist(root, data); err == nil {
				record.Result = hash
				record.State = "completed"
			}
		}
		finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if db.FinishOperation(finish, in, record.State, record.Result) != nil {
			return zero, ErrUnknown
		}
	}
	if e = db.Authorize(ctx, a, id, in.Scope); e != nil {
		return zero, e
	}
	r := Observation{Receipt: Receipt{Version: 1, ID: op, Session: id, Revision: a.Revision, Input: in.Scope.Digest, State: record.State}}
	if record.State == "completed" {
		raw, e := load(root, record.Result)
		if e != nil || !domain.ValidText(string(raw), 65536) {
			return zero, ErrUnknown
		}
		r.Response = string(raw)
		r.Digest = record.Result
		r.Size = len(raw)
		r.MIME = "text/plain; charset=utf-8"
	}
	return r, nil
}
