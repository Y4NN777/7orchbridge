package application

import (
	"bytes"
	"context"
	"crypto/sha256"
	"github.com/Y4NN777/7orchbridge/internal/domain"
	"github.com/Y4NN777/7orchbridge/internal/store"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type browserFixture struct{ calls int }

func (b *browserFixture) Capture(_ context.Context, _, _ string, in domain.Capture) ([]byte, error) {
	b.calls++
	sum := sha256.Sum256([]byte(in.Label))
	m := image.NewGray(image.Rect(0, 0, 640, 200))
	for y := 0; y < 32; y++ {
		for x := 0; x < 512; x++ {
			if sum[x/128]&(128>>((x/16)%8)) != 0 {
				m.SetGray(x, y, color.Gray{255})
			}
		}
	}
	var buf bytes.Buffer
	e := jpeg.Encode(&buf, m, nil)
	return buf.Bytes(), e
}
func TestCapture(t *testing.T) {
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
	a := store.Subject{Agent: "codex", Assignment: "a", Mission: "m", Revision: 3, Instance: "lab", Generation: strings.Repeat("b", 64)}
	g := store.Grant{ID: "g", Subject: a, Expires: time.Now().Add(time.Hour), Calls: []store.Scope{CaptureScope("Local-1")}}
	if e = db.Issue(ctx, g); e != nil {
		t.Fatal(e)
	}
	id, e := db.ReserveSession(ctx, a, "g")
	if e != nil {
		t.Fatal(e)
	}
	if e = db.ConfirmSession(ctx, a, id); e != nil {
		t.Fatal(e)
	}
	b := &browserFixture{}
	deadline := time.Now().Unix() + 80
	run := func(label string) (Receipt, error) { return Capture(ctx, db, b, root, a, "g", "op", label, deadline) }
	if _, e = run("other"); e != store.ErrDenied || b.calls != 0 {
		t.Fatal(e)
	}
	r, e := run("Local-1")
	if e != nil || r.State != "completed" || r.Revision != 3 {
		t.Fatal(r, e)
	}
	raw, e := os.ReadFile(filepath.Join(root, r.Digest[7:]))
	if e != nil || validPage(raw, "other") || !validPage(raw, "Local-1") {
		t.Fatal(e)
	}
	again, e := run("Local-1")
	if e != nil || again != r || b.calls != 1 {
		t.Fatal(again, e)
	}
	if e = os.WriteFile(filepath.Join(root, r.Digest[7:]), []byte("changed"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = run("Local-1"); e == nil || b.calls != 1 {
		t.Fatal("altered artifact")
	}
}

type disconnectedBrowser struct {
	disconnect context.CancelFunc
	signal     chan string
}

func (b *disconnectedBrowser) Signal(_ context.Context, _, _, session, op string) error {
	b.signal <- session + "/" + op
	return nil
}
func (b *disconnectedBrowser) Capture(ctx context.Context, _, _ string, in domain.Capture) ([]byte, error) {
	b.disconnect()
	select {
	case key := <-b.signal:
		if key == in.Session+"/"+in.Operation {
			return nil, domain.ErrCancelled
		}
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
	}
	return nil, ErrUnknown
}

func TestDisconnectAfterIntent(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(root, "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := store.Subject{Agent: "agent", Assignment: "a", Mission: "m", Revision: 1, Instance: "lab", Generation: strings.Repeat("a", 64)}
	if err = db.Issue(ctx, store.Grant{ID: "g", Subject: a, Expires: time.Now().Add(time.Hour), Calls: []store.Scope{CaptureScope("Stop")}}); err != nil {
		t.Fatal(err)
	}
	session, err := db.ReserveSession(ctx, a, "g")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.ConfirmSession(ctx, a, session); err != nil {
		t.Fatal(err)
	}
	live, cancel := context.WithCancel(ctx)
	defer cancel()
	host := &disconnectedBrowser{cancel, make(chan string, 1)}
	_, err = Capture(live, db, host, root, a, "g", "operation", "Stop", time.Now().Unix()+45)
	if err == nil {
		t.Fatal("disclosed after disconnect")
	}
	status, err := db.Control(ctx, a, "g", "operation", store.Observe)
	if err != nil || status.State != "cancelled" {
		t.Fatal(status.State, err)
	}
}

func (*browserFixture) Signal(context.Context, string, string, string, string) error { return nil }
