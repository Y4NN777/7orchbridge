package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Y4NN777/7orchbridge/internal/adapters/docker"
	"github.com/Y4NN777/7orchbridge/internal/store"
)

type sessionRuntime struct {
	fakeRuntime
	creates int
}

func (f *sessionRuntime) Context(_ context.Context, _, _, _, _ string, _ int64, create bool) error {
	if create {
		f.creates++
	}
	return nil
}
func TestAdminSessions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	f := &sessionRuntime{fakeRuntime: fakeRuntime{generation: strings.Repeat("a", 64)}}
	args := []string{f.generation, "grant", "agent", "assignment", "mission", "3"}
	issue := append(append([]string{}, args...), "4102444800", "B", "browser.open", "sha256:"+strings.Repeat("b", 64))
	run := func(verb string, a []string) error {
		_, e := sessionCommand(context.Background(), path, f, verb, "lab", a)
		return e
	}
	if e := run("session-issue", issue[:9]); e != docker.ErrInvalid {
		t.Fatal(e)
	}
	if e := run("session-issue", issue); e != nil {
		t.Fatal(e)
	}
	if e := run("session-open", args); e != nil {
		t.Fatal(e)
	}
	args[2] = "other"
	if e := run("session-check", args); e != store.ErrDenied {
		t.Fatal(e)
	}
	if e := run("session-revoke", args); e != store.ErrDenied {
		t.Fatal(e)
	}
	args[2] = "agent"
	if e := run("session-check", args); e != nil {
		t.Fatal(e)
	}
	if e := run("session-revoke", args); e != nil {
		t.Fatal(e)
	}
	if e := run("session-check", args); e != store.ErrDenied || f.creates != 1 {
		t.Fatal(e, f.creates)
	}
}

func TestCaptureCommand(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_, e := run(context.Background(), []string{"session-capture", "lab", strings.Repeat("a", 64), "g", "agent", "assignment", "m", "3", "op", "hello", "4102444800"})
	if e != store.ErrDenied {
		t.Fatal("missing grant", e)
	}
}
