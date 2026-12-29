package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Y4NN777/7orchbridge/internal/adapters/docker"
	"github.com/Y4NN777/7orchbridge/internal/store"
)

type fakeRuntime struct {
	generation string
	writes     int
	actual     bool
	fail       bool
}

func (f *fakeRuntime) Action(context.Context, string, string, string) (docker.Status, error) {
	return docker.Status{Generation: f.generation, Running: true}, nil
}
func (f *fakeRuntime) ProjectSetting(_ context.Context, _ string, _ string, value *bool) (bool, error) {
	if value != nil {
		f.writes++
		f.actual = *value
		if f.fail {
			return false, docker.ErrUnavailable
		}
	}
	return f.actual, nil
}
func TestConfigure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	gen := strings.Repeat("a", 64)
	f := &fakeRuntime{generation: gen, fail: true}
	ctx := context.Background()
	run := func(args ...string) (store.Configuration, error) { return configure(ctx, path, f, "lab", args) }
	if _, e := run(gen, "0", "True"); e != docker.ErrInvalid {
		t.Fatal(e)
	}
	if _, e := run("wrong", "0", "true"); e != docker.ErrConflict {
		t.Fatal(e)
	}
	if _, e := run(gen, "0", "true"); e != docker.ErrUnknown {
		t.Fatal(e)
	}
	if _, e := run(gen, "1", "false"); e != docker.ErrConflict || f.writes != 1 {
		t.Fatal("replayed", e)
	}
	got, e := run(gen)
	if e != nil || got.Pending || got.Revision != 1 || got.Drift || !*got.Actual {
		t.Fatal(got, e)
	}
	f.actual = false
	got, e = run(gen)
	if e != nil || !got.Drift || got.Pending {
		t.Fatal(got, e)
	}
	if _, e = run(gen, "0", "false"); e != docker.ErrConflict || f.writes != 1 {
		t.Fatal(e)
	}
	f.fail = false
	got, e = run(gen, "1", "false")
	if e != nil || got.Revision != 2 || got.Drift || f.writes != 2 {
		t.Fatal(got, e)
	}
}
func TestInstanceLock(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private")
	unlock, e := lockInstance(dir, "lab")
	if e != nil {
		t.Fatal(e)
	}
	defer unlock()
	if _, e = lockInstance(dir, "lab"); e != docker.ErrConflict {
		t.Fatal(e)
	}
	if _, e = lockInstance(dir, "../bad"); e != docker.ErrInvalid {
		t.Fatal(e)
	}
}
