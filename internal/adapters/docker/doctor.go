package docker

import (
	"context"
	"errors"
	"time"

	"github.com/Y4NN777/7orchbridge/assets"
)

var ErrIncompatible = errors.New("incompatible")
var ErrUnhealthy = errors.New("unhealthy")

// doctor runs only the embedded probe. No output stream or native key
// crosses the Engine boundary. Recheck ownership after observing its exit.
func (c Controller) doctor(ctx context.Context, id, image string) (Status, error) {
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	s, e := c.Action(ctx, "inspect", id, image)
	if e != nil {
		return Status{}, e
	}
	if !s.Running {
		return Status{}, ErrUnhealthy
	}
	if e = c.verifyArchive(ctx, s); e != nil {
		if e == ErrConflict {
			return Status{}, ErrIncompatible
		}
		return Status{}, e
	}
	var created struct{ ID string }
	cmd := []string{"/bin/bash", "-c", `source /ins/setup_venv.sh && cd /a0 && exec python -B -c "$1"`, "doctor", assets.Probe()}
	if e = c.call(ctx, "POST", "/containers/"+s.Generation+"/exec", map[string]any{"Cmd": cmd, "WorkingDir": "/a0"}, &created); e != nil {
		return Status{}, e
	}
	if !hash.MatchString(created.ID) {
		return Status{}, ErrUnknown
	}
	path := "/exec/" + created.ID
	if e = c.call(ctx, "POST", path+"/start", map[string]bool{"Detach": true}, nil); e != nil {
		return Status{}, e
	}
	for {
		var result struct {
			ID, ContainerID string
			Running         *bool
			ExitCode        *int
		}
		if e = c.call(ctx, "GET", path+"/json", nil, &result); e != nil {
			return Status{}, e
		}
		if result.ID != created.ID || result.ContainerID != s.Generation || result.Running == nil {
			return Status{}, ErrUnknown
		}
		if !*result.Running {
			if result.ExitCode == nil {
				return Status{}, ErrUnknown
			}
			switch *result.ExitCode {
			case 2:
				return Status{}, ErrIncompatible
			case 0:
				after, err := c.Action(ctx, "inspect", id, image)
				if err != nil {
					return Status{}, err
				}
				if after != s {
					return Status{}, ErrConflict
				}
				return after, nil
			default:
				return Status{}, ErrUnhealthy
			}
		}
		select {
		case <-ctx.Done():
			return Status{}, ErrUnknown
		case <-time.After(250 * time.Millisecond):
		}
	}
}
