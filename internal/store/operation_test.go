package store

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOperationJournal(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ops.db")
	db, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	a := Subject{Agent: "codex", Assignment: "a1", Mission: "m", Revision: 3, Instance: "lab", Generation: strings.Repeat("a", 64)}
	call := Scope{Mode: "B", Capability: "browser.capture", Digest: "sha256:" + strings.Repeat("b", 64)}
	delegate := Scope{Mode: "A", Capability: "agent.delegate", Digest: "sha256:" + strings.Repeat("c", 64)}
	g := Grant{ID: "g", Subject: a, Expires: time.Now().Add(time.Hour), Calls: []Scope{call, delegate}}
	if e = db.Issue(ctx, g); e != nil {
		t.Fatal(e)
	}
	id, e := db.ReserveSession(ctx, a, g.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = db.ConfirmSession(ctx, a, id); e != nil {
		t.Fatal(e)
	}
	req := Intent{ID: "op1", Session: id, Scope: call, Deadline: time.Now().Unix() + 120}
	wrong := req
	wrong.Scope.Mode = "A"
	if _, _, e = db.BeginOperation(ctx, a, wrong); e != ErrDenied {
		t.Fatal(e)
	}
	op, fresh, e := db.BeginOperation(ctx, a, req)
	if e != nil || !fresh || op.State != "dispatching" {
		t.Fatal(op, fresh, e)
	}
	db.Close()
	db, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	op, fresh, e = db.BeginOperation(ctx, a, req)
	if e != nil || fresh || op.State != "dispatching" {
		t.Fatal("redispatched", op, e)
	}
	wrong = req
	wrong.Deadline++
	if _, _, e = db.BeginOperation(ctx, a, wrong); e != ErrConflict {
		t.Fatal(e)
	}
	wrong = req
	wrong.ID = "op2"
	if _, _, e = db.BeginOperation(ctx, a, wrong); e != ErrConflict {
		t.Fatal("reused scope", e)
	}
	next := Intent{ID: "delegate", Session: id, Scope: delegate, Deadline: req.Deadline}
	if _, fresh, err := db.BeginOperation(ctx, a, next); err != ErrConflict || fresh {
		t.Fatal("overlap after restart", fresh, err)
	}
	if e = db.FinishOperation(ctx, req, "unknown", ""); e != nil {
		t.Fatal(e)
	}
	if e = db.FinishOperation(ctx, req, "completed", "sha256:"+strings.Repeat("a", 64)); e != ErrConflict {
		t.Fatal(e)
	}
	op, fresh, e = db.BeginOperation(ctx, a, req)
	if e != nil || fresh || op.State != "unknown" {
		t.Fatal(op, e)
	}
	if _, fresh, err := db.BeginOperation(ctx, a, next); err != ErrConflict || fresh {
		t.Fatal("unknown outcome released session", fresh, err)
	}
	page, e := db.OperationEvents(ctx, a, g.ID, 0, 1)
	if e != nil || len(page.Events) != 1 || !page.More || page.Events[0].Operation != req.ID || page.Events[0].State != "dispatching" {
		t.Fatal(page, e)
	}
	last, e := db.OperationEvents(ctx, a, g.ID, page.Cursor, 1)
	if e != nil || len(last.Events) != 1 || last.More || last.Events[0].State != "unknown" || last.Cursor <= page.Cursor {
		t.Fatal(last, e)
	}
	if _, e = db.OperationEvents(ctx, a, g.ID, last.Cursor+1, 1); e != ErrConflict {
		t.Fatal("foreign cursor", e)
	}
	if _, e = db.OperationEvents(ctx, a, g.ID, 0, 101); e != ErrDenied {
		t.Fatal("limit", e)
	}
	b := a
	b.Agent = "other"
	if _, e = db.OperationEvents(ctx, b, g.ID, 0, 10); e != ErrDenied {
		t.Fatal("wrong agent", e)
	}
	if e = db.Revoke(ctx, g.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = db.OperationEvents(ctx, a, g.ID, 0, 1); e != ErrDenied {
		t.Fatal("revoked", e)
	}
	if _, _, e = db.BeginOperation(ctx, a, req); e != ErrDenied {
		t.Fatal(e)
	}
}
func TestCancellation(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ops.db")
	db, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	a := Subject{Agent: "codex", Assignment: "a1", Mission: "m", Revision: 3, Instance: "lab", Generation: strings.Repeat("a", 64)}
	call := Scope{Mode: "B", Capability: "browser.capture", Digest: "sha256:" + strings.Repeat("b", 64)}
	delegate := Scope{Mode: "A", Capability: "agent.delegate", Digest: "sha256:" + strings.Repeat("c", 64)}
	g := Grant{ID: "g", Subject: a, Expires: time.Now().Add(time.Hour), Calls: []Scope{call, delegate}}
	if e = db.Issue(ctx, g); e != nil {
		t.Fatal(e)
	}
	id, e := db.ReserveSession(ctx, a, g.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = db.ConfirmSession(ctx, a, id); e != nil {
		t.Fatal(e)
	}
	req := Intent{ID: "op1", Session: id, Scope: call, Deadline: time.Now().Unix() + 120}
	wrong := req
	wrong.Scope.Mode = "A"
	if _, _, e = db.BeginOperation(ctx, a, wrong); e != ErrDenied {
		t.Fatal(e)
	}
	op, fresh, e := db.BeginOperation(ctx, a, req)
	if e != nil || !fresh || op.State != "dispatching" {
		t.Fatal(op, fresh, e)
	}

	other := a
	other.Revision++
	if _, e = db.Control(ctx, other, g.ID, req.ID, RequestCancel); e != ErrDenied {
		t.Fatal(e)
	}
	if e = db.FinishOperation(ctx, req, "cancelled", ""); e != ErrConflict {
		t.Fatal(e)
	}
	for range 2 {
		op, e = db.Control(ctx, a, g.ID, req.ID, RequestCancel)
		if e != nil || op.State != "cancel_requested" {
			t.Fatal(op, e)
		}
	}
	db.Close()
	db, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	next := Intent{ID: "delegate", Session: id, Scope: delegate, Deadline: req.Deadline}
	if _, fresh, err := db.BeginOperation(ctx, a, next); err != ErrConflict || fresh {
		t.Fatal("pending cancellation released session", fresh, err)
	}
	if e = db.FinishOperation(ctx, req, "cancelled", ""); e != nil {
		t.Fatal(e)
	}
	op, e = db.Control(ctx, a, g.ID, req.ID, RecoverOrphan)
	if e != nil || op.State != "cancelled" {
		t.Fatal(op, e)
	}
	page, e := db.OperationEvents(ctx, a, g.ID, 0, 10)
	if e != nil || len(page.Events) != 3 || page.Events[1].State != "cancel_requested" || page.Events[2].State != "cancelled" {
		t.Fatal(page, e)
	}
	if _, fresh, err := db.BeginOperation(ctx, a, next); err != nil || !fresh {
		t.Fatal("confirmed cancellation retained session", fresh, err)
	}
}

func TestMixedSessionRace(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "mixed.db")
	var peers [2]*Store
	for i := range peers {
		db, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		peers[i] = db
	}
	a := Subject{Agent: "codex", Assignment: "review", Mission: "m", Revision: 3, Instance: "lab", Generation: strings.Repeat("a", 64)}
	calls := []Scope{
		{Mode: "A", Capability: "agent.delegate", Digest: "sha256:" + strings.Repeat("b", 64)},
		{Mode: "B", Capability: "browser.capture", Digest: "sha256:" + strings.Repeat("c", 64)},
	}
	g := Grant{ID: "mixed", Subject: a, Expires: time.Now().Add(time.Hour), Calls: calls}
	if err := peers[0].Issue(ctx, g); err != nil {
		t.Fatal(err)
	}
	id, err := peers[0].ReserveSession(ctx, a, g.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = peers[0].ConfirmSession(ctx, a, id); err != nil {
		t.Fatal(err)
	}
	type result struct {
		intent Intent
		fresh  bool
		err    error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for i, db := range peers {
		go func() {
			in := Intent{ID: calls[i].Mode, Session: id, Scope: calls[i], Deadline: time.Now().Unix() + 120}
			<-start
			_, fresh, err := db.BeginOperation(ctx, a, in)
			results <- result{in, fresh, err}
		}()
	}
	close(start)
	first, second := <-results, <-results
	if second.fresh {
		first, second = second, first
	}
	if !first.fresh || first.err != nil || second.fresh || second.err != ErrConflict {
		t.Fatalf("expected exactly one lease holder: %+v %+v", first, second)
	}
	if err = peers[0].FinishOperation(ctx, first.intent, "completed", "sha256:"+strings.Repeat("d", 64)); err != nil {
		t.Fatal(err)
	}
	if _, fresh, err := peers[1].BeginOperation(ctx, a, second.intent); err != nil || !fresh {
		t.Fatal("loser could not acquire released session", fresh, err)
	}
}
