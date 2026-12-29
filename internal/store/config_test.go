package store

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfiguration(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.db")
	gen := strings.Repeat("a", 64)
	db, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	first, e := db.BeginChange(ctx, "lab", gen, 0, false)
	if e != nil || first.Revision != 1 {
		t.Fatal(first, e)
	}
	db.Close()
	db, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.BeginChange(ctx, "lab", gen, 1, true); !errors.Is(e, ErrConflict) {
		t.Fatal("replayed unresolved change", e)
	}
	report, e := db.Observe(ctx, "lab", gen, 1, true)
	if e != nil || !report.Drift || !report.Pending {
		t.Fatal(report, e)
	}
	report, e = db.Observe(ctx, "lab", gen, 1, false)
	if e != nil || report.Pending || report.Drift {
		t.Fatal(report, e)
	}
	if _, e = db.BeginChange(ctx, "lab", gen, 0, true); !errors.Is(e, ErrConflict) {
		t.Fatal("stale revision", e)
	}
	if _, e = db.BeginChange(ctx, "lab", gen, 1, true); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Observe(ctx, "lab", gen, 1, true); !errors.Is(e, ErrConflict) {
		t.Fatal("stale read", e)
	}
	current, e := db.Current(ctx, "lab", strings.Repeat("b", 64))
	if e != nil || current.Revision != 0 || current.Desired != nil {
		t.Fatal(current, e)
	}
	var events int
	if e = db.db.QueryRow("SELECT COUNT(*) FROM events").Scan(&events); e != nil || events != 4 {
		t.Fatal(events, e)
	}
}

func TestConcurrentChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		db, e := Open(path)
		if e != nil {
			t.Fatal(e)
		}
		defer db.Close()
		go func() {
			_, e := db.BeginChange(context.Background(), "lab", strings.Repeat("a", 64), 0, true)
			results <- e
		}()
	}
	a, b := <-results, <-results
	if !(a == nil && errors.Is(b, ErrConflict) || b == nil && errors.Is(a, ErrConflict)) {
		t.Fatal(a, b)
	}
}

func TestIntentRollbackOnJournalFailure(t *testing.T) {
	s, e := Open(filepath.Join(t.TempDir(), "db"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if _, e = s.db.Exec("CREATE TRIGGER unavailable BEFORE INSERT ON events BEGIN SELECT RAISE(ABORT,'unavailable'); END"); e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	if _, e = s.BeginChange(ctx, "lab", "gen", 0, true); e == nil {
		t.Fatal("unlogged intent")
	}
	c, e := s.Current(ctx, "lab", "gen")
	if e != nil || c.Revision != 0 {
		t.Fatal(c, e)
	}
}
