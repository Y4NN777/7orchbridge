package main

import (
	"context"
	"github.com/Y4NN777/7orchbridge/internal/store"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLostController(t *testing.T) {
	ctx := context.Background()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".local", "state", "7orchbridge")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	db, e := store.Open(filepath.Join(dir, "bridge.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a := store.Subject{Agent: "agent", Assignment: "task", Mission: "m", Revision: 1, Instance: "lab", Generation: strings.Repeat("a", 64)}
	call := store.Scope{Mode: "B", Capability: "browser.capture", Digest: "sha256:" + strings.Repeat("f", 64)}
	if e = db.Issue(ctx, store.Grant{ID: "g", Subject: a, Expires: time.Now().Add(time.Hour), Calls: []store.Scope{call}}); e != nil {
		t.Fatal(e)
	}
	session, e := db.ReserveSession(ctx, a, "g")
	if e != nil {
		t.Fatal(e)
	}
	if e = db.ConfirmSession(ctx, a, session); e != nil {
		t.Fatal(e)
	}
	unlock, e := lockInstance(dir, "lab")
	if e != nil {
		t.Fatal(e)
	}
	intent := store.Intent{ID: "op", Session: session, Scope: call, Deadline: time.Now().Unix() + 60}
	if _, fresh, e := db.BeginOperation(ctx, a, intent); e != nil || !fresh {
		t.Fatal(e)
	}
	h := operationHandler([]string{"lab", a.Generation, "g", "agent", "task", "m", "1"}, sessionHandler(nil))
	check := func(state string) {
		r := httptest.NewRequest("GET", "http://bridge/v1/operations/op", nil)
		r.Header.Set("X-Bridge-Session", session)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"`+state+`"`) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	check("dispatching")
	unlock()
	check("unknown")
	if op, fresh, e := db.BeginOperation(ctx, a, intent); e != nil || fresh || op.State != "unknown" {
		t.Fatal(op, e)
	}
}
