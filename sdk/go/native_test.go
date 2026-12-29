package bridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Explicit opt-in. Uses a dedicated running fixture with offline vocabulary.
func TestNativeSession(t *testing.T) {
	gen := os.Getenv("ORCHBRIDGE_TEST_GENERATION")
	if gen == "" {
		t.Skip("set ORCHBRIDGE_TEST_GENERATION for the dedicated fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 130*time.Second)
	defer cancel()
	scope := []string{"qualification", gen, fmt.Sprintf("sdk-%d", time.Now().UnixNano()), "sdk-agent", "assignment", "fixture", "1"}
	command := func(verb string, extra ...string) *exec.Cmd {
		args := append([]string{verb}, scope...)
		return exec.CommandContext(ctx, "../../bin/7orchbridge", append(args, extra...)...)
	}
	label := scope[2]
	input := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(fmt.Sprintf(`{"label":"%s"}`, label))))
	if e := command("session-issue", fmt.Sprint(time.Now().Unix()+300), "B", "browser.capture", input).Run(); e != nil {
		t.Fatal("issue", e)
	}
	revoked := false
	defer func() {
		if !revoked {
			_ = command("session-revoke").Run()
		}
	}()
	server := command("serve-session")
	stdout, e := server.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = server.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { server.Process.Signal(os.Interrupt); server.Wait() }()
	var ready struct {
		Socket  string
		Version int
	}
	if e = json.NewDecoder(stdout).Decode(&ready); e != nil || ready.Version != 1 {
		t.Fatal("startup", e)
	}
	client, e := New(ready.Socket)
	if e != nil {
		t.Fatal(e)
	}
	first, e := client.Open(ctx)
	if e != nil {
		t.Fatal("native bind", e)
	}
	if first.Grant != scope[2] || first.Agent != "sdk-agent" || first.Assignment != "assignment" || first.Mission != "fixture" || first.Revision != 1 || first.Instance != "qualification" || first.Generation != gen {
		t.Fatal("native identity mismatch")
	}
	if _, e = client.Open(ctx); e != ErrConflict {
		t.Fatal("duplicate", e)
	}
	second, e := client.Observe(ctx)
	if e != nil || second != first {
		t.Fatal("observe", e)
	}
	deadline := time.Now().Add(45 * time.Second)
	wrong := first
	wrong.ID = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if _, e = client.Capture(ctx, wrong, label, label, deadline); e != ErrDenied {
		t.Fatal("wrong session", e)
	}
	shot, e := client.Capture(ctx, first, label, label, deadline)
	if e != nil || shot.State != "completed" || len(shot.Data) == 0 || shot.Input != input || shot.Revision != 1 {
		t.Fatal("capture", shot.State, e)
	}
	repeat, e := client.Capture(ctx, first, label, label, deadline)
	if e != nil || !bytes.Equal(repeat.Data, shot.Data) {
		t.Fatal("duplicate", e)
	}
	start, e := client.Events(ctx, first.ID, 0, 1)
	if e != nil || !start.More || len(start.Events) != 1 || start.Events[0].State != "dispatching" || start.Events[0].Operation != label {
		t.Fatal("first page", e)
	}
	resumed, e := New(ready.Socket)
	if e != nil {
		t.Fatal(e)
	}
	end, e := resumed.Events(ctx, first.ID, start.Cursor, 1)
	if e != nil || end.More || len(end.Events) != 1 || end.Events[0].State != "completed" || end.Events[0].Operation != label {
		t.Fatal("resume", e)
	}
	if _, e = resumed.Events(ctx, first.ID, end.Cursor+1, 1); e != ErrConflict {
		t.Fatal("foreign cursor", e)
	}
	if e = command("session-revoke").Run(); e != nil {
		t.Fatal("revoke", e)
	}
	revoked = true
	if _, e = client.Events(ctx, first.ID, 0, 1); e != ErrDenied {
		t.Fatal("event after withdrawal", e)
	}
	if _, e = client.Capture(ctx, first, label, label, deadline); e != ErrDenied {
		t.Fatal("artifact after withdrawal", e)
	}
	if _, e = client.Observe(ctx); e != ErrDenied {
		t.Fatal("withdrawal", e)
	}
}
