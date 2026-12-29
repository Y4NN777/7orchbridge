package application

import (
	"context"
	"github.com/Y4NN777/7orchbridge/internal/domain"
	"github.com/Y4NN777/7orchbridge/internal/store"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type delegateFixture struct{ calls int }

func (f *delegateFixture) Delegate(_ context.Context, _, _ string, req domain.Delegation) ([]byte, error) {
	f.calls++
	if req.Message == "Lost" {
		return nil, ErrUnknown
	}
	return []byte("Observation"), nil
}
func TestDelegation(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if e := os.Chmod(root, 0700); e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(filepath.Join(root, "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a := store.Subject{Agent: "agent", Assignment: "task", Mission: "m", Revision: 1, Instance: "lab", Generation: strings.Repeat("a", 64)}
	if e = db.Issue(ctx, store.Grant{ID: "g", Subject: a, Expires: time.Now().Add(time.Hour), Calls: []store.Scope{DelegateScope("Review"), DelegateScope("Lost"), CaptureScope("Page")}}); e != nil {
		t.Fatal(e)
	}
	session, e := db.ReserveSession(ctx, a, "g")
	if e != nil {
		t.Fatal(e)
	}
	if e = db.ConfirmSession(ctx, a, session); e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Unix() + 45
	host := new(delegateFixture)
	call := func(id, message string) (Observation, error) {
		return Delegate(ctx, db, host, root, a, "g", session, id, message, deadline)
	}
	if _, e = call("op", "Page"); e != store.ErrDenied || host.calls != 0 {
		t.Fatal(e)
	}
	for range 2 {
		r, e := call("op", "Review")
		if e != nil || r.State != "completed" || r.Session != session || r.Response != "Observation" || r.Digest != digest([]byte(r.Response)) || host.calls != 1 {
			t.Fatal(r, e)
		}
	}
	b := new(browserFixture)
	shot, e := Capture(ctx, db, b, root, a, "g", "shot", "Page", deadline)
	if e != nil || shot.State != "completed" || shot.Session != session || b.calls != 1 || host.calls != 1 {
		t.Fatal(shot, e)
	}
	for range 2 {
		r, e := call("lost", "Lost")
		if e != nil || r.State != "unknown" || r.Response != "" || host.calls != 2 {
			t.Fatal(r, e)
		}
	}
	if e = db.Revoke(ctx, "g"); e != nil {
		t.Fatal(e)
	}
	if _, e = call("op", "Review"); e != store.ErrDenied {
		t.Fatal(e)
	}
}
