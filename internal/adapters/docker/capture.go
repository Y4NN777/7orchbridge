package docker

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"github.com/Y4NN777/7orchbridge/assets"
	"github.com/Y4NN777/7orchbridge/internal/domain"
)

type captureBuffer struct{ data bytes.Buffer }

func (b *captureBuffer) Write(p []byte) (int, error) {
	if len(p) > 1<<20-b.data.Len() {
		return 0, ErrUnknown
	}
	return b.data.Write(p)
}

// Capture runs a fixed program with JSON on stdin. Only the raw bounded
// artifact crosses stdout. Native messages, keys and stderr stay private.
func (c Controller) Capture(ctx context.Context, id, generation string, in domain.Capture) ([]byte, error) {
	if in.Protocol != 1 || in.Action != "browser.capture" || in.Deadline > in.Expires || in.Deadline <= time.Now().Unix() {
		return nil, ErrInvalid
	}
	return c.exchange(ctx, id, generation, "capture", in.Deadline, in)
}

func (c Controller) Delegate(ctx context.Context, id, generation string, in domain.Delegation) ([]byte, error) {
	if in.Protocol != 1 || in.Action != "agent.delegate" || !domain.ValidText(in.Message, 4096) || in.Deadline > in.Expires || in.Deadline <= time.Now().Unix() {
		return nil, ErrInvalid
	}
	return c.exchange(ctx, id, generation, "delegate", in.Deadline, in)
}

func (c Controller) exchange(ctx context.Context, id, generation, mode string, deadline int64, in any) ([]byte, error) {
	ctx, cancel := context.WithDeadline(ctx, time.Unix(deadline, 0))
	defer cancel()
	s, e := c.Action(ctx, "inspect", id, QualifiedImage)
	if e != nil {
		return nil, e
	}
	if !s.Running || s.Generation != generation {
		return nil, ErrConflict
	}
	if e = c.verifyArchive(ctx, s); e != nil {
		return nil, e
	}
	raw, e := json.Marshal(in)
	if e != nil || len(raw) > 32767 || mode == "capture" && len(raw) > 4095 {
		return nil, ErrInvalid
	}
	cmd := exec.CommandContext(ctx, "docker", "--host", "unix:///var/run/docker.sock", "exec", "-i", "-w", "/a0", generation, "/bin/bash", "-c", `source /ins/setup_venv.sh >/dev/null && cd /a0 && exec python -B -c "$1" "$2"`, "probe", assets.Probe(), mode)
	cmd.Stdin = bytes.NewReader(raw)
	var out captureBuffer
	cmd.Stdout = &out
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	exit, ok := err.(*exec.ExitError)
	stopped := mode == "capture" && ok && exit.ExitCode() == 42 && out.data.Len() == 0
	if !stopped && (err != nil || out.data.Len() == 0) {
		return nil, ErrUnknown
	}
	after, e := c.Action(ctx, "inspect", id, QualifiedImage)
	if e != nil || after != s {
		return nil, ErrUnknown
	}
	if stopped {
		return nil, domain.ErrCancelled
	}
	return out.data.Bytes(), nil
}

// Signal only the immutable generation and exact session/operation. Creating
// the marker is never evidence that the native operation actually stopped.
func (c Controller) Signal(ctx context.Context, id, generation, session, operation string) error {
	s, e := c.Action(ctx, "inspect", id, QualifiedImage)
	if e != nil || !s.Running || s.Generation != generation {
		return ErrConflict
	}
	if e = c.verifyArchive(ctx, s); e != nil {
		return e
	}
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(session+":"+operation)))
	const signal = `import os,sys
try:
    os.close(os.open("/tmp/orchbridge-cancel-"+sys.argv[1],os.O_CREAT|os.O_EXCL|os.O_NOFOLLOW|os.O_WRONLY,0o600))
except FileExistsError:
    pass`
	cmd := exec.CommandContext(ctx, "docker", "--host", "unix:///var/run/docker.sock", "exec", generation, "python3", "-B", "-c", signal, key)
	if cmd.Run() != nil {
		return ErrUnknown
	}
	return nil
}
