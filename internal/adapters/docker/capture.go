package docker

import (
	"bytes"
	"context"
	"encoding/json"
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
	ctx, cancel := context.WithDeadline(ctx, time.Unix(in.Deadline, 0))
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
	if e != nil || len(raw) > 4095 {
		return nil, ErrInvalid
	}
	cmd := exec.CommandContext(ctx, "docker", "--host", "unix:///var/run/docker.sock", "exec", "-i", "-w", "/a0", generation, "/bin/bash", "-c", `source /ins/setup_venv.sh >/dev/null && cd /a0 && exec python -B -c "$1" capture`, "probe", assets.Probe())
	cmd.Stdin = bytes.NewReader(raw)
	var out captureBuffer
	cmd.Stdout = &out
	cmd.WaitDelay = time.Second
	if cmd.Run() != nil || out.data.Len() == 0 {
		return nil, ErrUnknown
	}
	after, e := c.Action(ctx, "inspect", id, QualifiedImage)
	if e != nil || after != s {
		return nil, ErrUnknown
	}
	return out.data.Bytes(), nil
}
