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
	issue := []string{fmt.Sprint(time.Now().Unix() + 300)}
	for _, name := range []string{label, label + "-stop", label + "-lost", label + "-disconnect"} {
		digest := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(fmt.Sprintf(`{"label":"%s"}`, name))))
		issue = append(issue, "B", "browser.capture", digest)
	}
	if e := command("session-issue", issue...).Run(); e != nil {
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
	waitDispatch := func(name string) {
		t.Helper()
		for range 100 {
			status, err := resumed.Status(ctx, first.ID, name)
			if err == nil && status.State == "dispatching" {
				return
			}
			if err != ErrDenied {
				t.Fatal("dispatch", status.State, err)
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("dispatch timeout")
	}
	stop := label + "-stop"
	done := make(chan string, 1)
	go func() {
		r, err := client.Capture(ctx, first, stop, stop, time.Now().Add(45*time.Second))
		if err != nil {
			done <- err.Error()
			return
		}
		done <- r.State
	}()
	waitDispatch(stop)
	if _, err := resumed.Cancel(ctx, wrong.ID, stop); err != ErrDenied {
		t.Fatal("foreign cancel", err)
	}
	state, err := resumed.Cancel(ctx, first.ID, stop)
	if err != nil || state.State != "cancel_requested" && state.State != "cancelled" {
		t.Fatal("request", state.State, err)
	}
	if got := <-done; got != "cancelled" {
		t.Fatal("ack", got)
	}
	state, err = resumed.Cancel(ctx, first.ID, stop)
	if err != nil || state.State != "cancelled" {
		t.Fatal("cancel replay", state.State, err)
	}
	t.Log("native cancellation acknowledged and duplicate stable")
	lost := label + "-lost"
	until := time.Now().Add(45 * time.Second)
	child := command("session-capture", lost, lost, fmt.Sprint(until.Unix()))
	if err = child.Start(); err != nil {
		t.Fatal(err)
	}
	defer child.Process.Kill()
	waitDispatch(lost)
	if err = child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if child.Wait() == nil {
		t.Fatal("expected interruption")
	}
	state, err = resumed.Status(ctx, first.ID, lost)
	if err != nil || state.State != "unknown" {
		t.Fatal("recovery", state.State, err)
	}
	replay, err := client.Capture(ctx, first, lost, lost, until)
	if err != nil || replay.State != "unknown" {
		t.Fatal("replay", replay.State, err)
	}
	page, err := resumed.Events(ctx, first.ID, end.Cursor, 10)
	if err != nil || len(page.Events) != 5 {
		t.Fatal("events", page, err)
	}
	for i, want := range []string{"dispatching", "cancel_requested", "cancelled", "dispatching", "unknown"} {
		if page.Events[i].State != want {
			t.Fatal(page)
		}
	}
	t.Log("controller killed after intent, unknown preserved without redispatch")
	disconnected := label + "-disconnect"
	live, disconnect := context.WithCancel(ctx)
	defer disconnect()
	returned := make(chan error, 1)
	go func() {
		_, err := client.Capture(live, first, disconnected, disconnected, time.Now().Add(45*time.Second))
		returned <- err
	}()
	waitDispatch(disconnected)
	disconnect()
	if err := <-returned; err == nil {
		t.Fatal("result after disconnect")
	}
	for range 180 {
		state, err = resumed.Status(ctx, first.ID, disconnected)
		if err != nil || state.State == "cancelled" {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if err != nil || state.State != "cancelled" {
		t.Fatal("disconnect", state.State, err)
	}
	t.Log("disconnected caller, independent client verified native acknowledgement")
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
