package application

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Y4NN777/7orchbridge/internal/store"
)

type runtimeFixture struct {
	writes, reads    int
	session, binding string
}

func (f *runtimeFixture) Context(ctx context.Context, id, generation, session, binding string, expires int64, create bool) error {
	if create {
		f.writes++
		f.session, f.binding = session, binding
		return errors.New("lost result")
	}
	f.reads++
	if session != f.session || binding != f.binding || len(binding) != 64 {
		return errors.New("wrong binding")
	}
	return nil
}
func TestReconcile(t *testing.T) {
	db, e := store.Open(filepath.Join(t.TempDir(), "state"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	ctx := context.Background()
	f := &runtimeFixture{}
	a := store.Subject{Agent: "codex", Mission: "m", Revision: 3, Assignment: "a", Instance: "lab", Generation: strings.Repeat("a", 64)}
	grant := store.Grant{ID: "g", Subject: a, Expires: time.Now().Add(time.Hour), Calls: []store.Scope{{Mode: "B", Capability: "browser.open", Digest: "sha256:" + strings.Repeat("a", 64)}}}
	if e = db.Issue(ctx, grant); e != nil {
		t.Fatal(e)
	}
	if _, e = Session(ctx, db, f, a, grant.ID, true); e != ErrUnknown {
		t.Fatal(e)
	}
	if _, e = Session(ctx, db, f, a, grant.ID, true); e != store.ErrConflict {
		t.Fatal("replay", e)
	}
	b := a
	b.Agent = "other"
	if _, e = Session(ctx, db, f, b, grant.ID, false); e != store.ErrDenied || f.reads != 0 {
		t.Fatal("wrong agent", e)
	}
	for i := 0; i < 2; i++ {
		result, e := Session(ctx, db, f, a, grant.ID, false)
		if e != nil || !result.Bound || result.ID != f.session || f.writes != 1 {
			t.Fatal(result, e)
		}
	}
	if e = db.Revoke(ctx, grant.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = Session(ctx, db, f, a, grant.ID, false); e != store.ErrDenied || f.reads != 2 {
		t.Fatal("revoked", e)
	}
}
