package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSessionScope(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.db")
	db, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC().Truncate(time.Second)
	subject := Subject{Agent: "codex", Assignment: "a1", Mission: "m", Revision: 3, Instance: "lab", Generation: strings.Repeat("a", 64)}
	scope := Scope{Mode: "B", Capability: "browser.open", Digest: "sha256:" + strings.Repeat("b", 64)}
	g := Grant{ID: "g", Subject: subject, Expires: now.Add(time.Minute), Calls: []Scope{scope}}
	if e = db.Issue(ctx, g); e != nil {
		t.Fatal(e)
	}
	if e = db.Issue(ctx, g); e != ErrConflict {
		t.Fatal("reissued", e)
	}
	other := subject
	other.Agent = "claude-code"
	if _, e = db.ReserveSession(ctx, other, g.ID); e != ErrDenied {
		t.Fatal("other agent", e)
	}
	id, e := db.ReserveSession(ctx, subject, g.ID)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.ReserveSession(ctx, subject, g.ID); e != ErrConflict {
		t.Fatal("duplicate", e)
	}
	if e = db.Authorize(ctx, subject, id, scope); e != ErrDenied {
		t.Fatal("pending", e)
	}
	db.Close()
	db, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = db.ConfirmSession(ctx, other, id); e != ErrDenied {
		t.Fatal(e)
	}
	if e = db.ConfirmSession(ctx, subject, id); e != nil {
		t.Fatal(e)
	}
	if e = db.Authorize(ctx, subject, id, scope); e != nil {
		t.Fatal(e)
	}
	if e = db.Authorize(ctx, subject, id+"x", scope); e != ErrDenied {
		t.Fatal("other session", e)
	}
	for _, field := range []string{"agent", "assignment", "generation", "instance", "revision", "mission", "mode", "capability", "digest"} {
		who, call := subject, scope
		switch field {
		case "agent":
			who.Agent = "claude-code"
		case "assignment":
			who.Assignment = "bad"
		case "generation":
			who.Generation = strings.Repeat("f", 64)
		case "instance":
			who.Instance = "bad"
		case "revision":
			who.Revision++
		case "mission":
			who.Mission = "bad"
		case "mode":
			call.Mode = "A"
		case "capability":
			call.Capability = "browser.screenshot"
		case "digest":
			call.Digest = "sha256:" + strings.Repeat("c", 64)
		}
		if e = db.Authorize(ctx, who, id, call); e != ErrDenied {
			t.Fatal(field, e)
		}
	}
	if e = db.Revoke(ctx, g.ID); e != nil {
		t.Fatal(e)
	}
	if e = db.Authorize(ctx, subject, id, scope); e != ErrDenied {
		t.Fatal("revocation", e)
	}
	g.ID = "expired"
	g.Expires = now
	if e = db.Issue(ctx, g); e != ErrDenied {
		t.Fatal("expired", e)
	}
	g.Expires = now.Add(time.Minute)
	g.Calls[0].Capability = "shell.any"
	if e = db.Issue(ctx, g); e != ErrDenied {
		t.Fatal("unsupported", e)
	}
}

func TestMigrationAndLiveExpiry(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db")
	old, e := sql.Open("sqlite", path)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = old.Exec(schema + "INSERT INTO configurations VALUES('lab','old',3,1,1,0)"); e != nil {
		t.Fatal(e)
	}
	old.Close()
	db, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	oldConfig, e := db.Current(ctx, "lab", "old")
	if e != nil || oldConfig.Revision != 3 || !*oldConfig.Actual {
		t.Fatal(oldConfig, e)
	}
	subject := Subject{Agent: "worker", Assignment: "ticket", Mission: "m", Revision: 2, Instance: "lab", Generation: strings.Repeat("a", 64)}
	call := Scope{Mode: "A", Capability: "agent.delegate", Digest: "sha256:" + strings.Repeat("a", 64)}
	g := Grant{ID: "valid", Subject: subject, Expires: time.Now().Add(time.Hour), Calls: []Scope{call}}
	if e = db.Issue(ctx, g); e != nil {
		t.Fatal(e)
	}
	id, e := db.ReserveSession(ctx, subject, g.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = db.ConfirmSession(ctx, subject, id); e != nil {
		t.Fatal(e)
	}
	if e = db.Authorize(ctx, subject, id, call); e != nil {
		t.Fatal(e)
	}
	if _, e = db.db.Exec("UPDATE grants SET expires=unixepoch() WHERE id='valid'"); e != nil {
		t.Fatal(e)
	}
	if e = db.Authorize(ctx, subject, id, call); e != ErrDenied {
		t.Fatal("expired live binding", e)
	}
}
