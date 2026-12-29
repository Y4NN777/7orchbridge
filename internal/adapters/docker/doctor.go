package docker

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/Y4NN777/7orchbridge/assets"
)

var ErrIncompatible = errors.New("incompatible")
var ErrUnhealthy = errors.New("unhealthy")

// doctor runs only the embedded probe. No output stream or native key
// crosses the Engine boundary. Recheck ownership after observing its exit.
func (c Controller) doctor(ctx context.Context, id, image string) (Status, error) {
	s, _, err := c.runProbe(ctx, id, image, "", "")
	return s, err
}

// ProjectSetting stages a single persisted native setting. A nil desired
// value always reads. The UI process may need a restart to reload it.
func (c Controller) ProjectSetting(ctx context.Context, id, generation string, desired *bool) (bool, error) {
	if !hash.MatchString(generation) {
		return false, ErrInvalid
	}
	action := "read"
	if desired != nil {
		if *desired {
			action = "enable"
		} else {
			action = "disable"
		}
	}
	_, value, err := c.runProbe(ctx, id, QualifiedImage, generation, action)
	return value, err
}

// LocalTextRoutes checks configuration shape only. It does not start a
// model, validate reachability, grant a session or authorize delegation.
func (c Controller) LocalTextRoutes(ctx context.Context, id, generation string) (bool, error) {
	if !hash.MatchString(generation) {
		return false, ErrInvalid
	}
	_, value, err := c.runProbe(ctx, id, QualifiedImage, generation, "local-text-routes")
	return value, err
}

func (c Controller) runProbe(ctx context.Context, id, image, generation, action string) (Status, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	s, e := c.Action(ctx, "inspect", id, image)
	if e != nil {
		return Status{}, false, e
	}
	if generation != "" && generation != s.Generation {
		return Status{}, false, ErrConflict
	}
	if !s.Running {
		return Status{}, false, ErrUnhealthy
	}
	if e = c.verifyArchive(ctx, s); e != nil {
		if e == ErrConflict {
			return Status{}, false, ErrIncompatible
		}
		return Status{}, false, e
	}
	var created struct{ ID string }
	cmd := []string{"/bin/bash", "-c", `source /ins/setup_venv.sh && cd /a0 && exec python -B -c "$@"`, "doctor", assets.Probe()}
	if action != "" {
		cmd = append(cmd, action)
	}
	if e = c.call(ctx, "POST", "/containers/"+s.Generation+"/exec", map[string]any{"Cmd": cmd, "WorkingDir": "/a0"}, &created); e != nil {
		return Status{}, false, e
	}
	if !hash.MatchString(created.ID) {
		return Status{}, false, ErrUnknown
	}
	path := "/exec/" + created.ID
	if e = c.call(ctx, "POST", path+"/start", map[string]bool{"Detach": true}, nil); e != nil {
		return Status{}, false, e
	}
	for {
		var result struct {
			ID, ContainerID string
			Running         *bool
			ExitCode        *int
		}
		if e = c.call(ctx, "GET", path+"/json", nil, &result); e != nil {
			return Status{}, false, e
		}
		if result.ID != created.ID || result.ContainerID != s.Generation || result.Running == nil {
			return Status{}, false, ErrUnknown
		}
		if !*result.Running {
			if result.ExitCode == nil {
				return Status{}, false, ErrUnknown
			}
			switch *result.ExitCode {
			case 2:
				return Status{}, false, ErrIncompatible
			case 0, 10, 11, 12, 13, 14:
				if (*result.ExitCode == 13 || *result.ExitCode == 14) != (action == "local-text-routes") {
					return Status{}, false, ErrUnknown
				}
				if (*result.ExitCode == 12) != strings.HasPrefix(action, "{") {
					return Status{}, false, ErrUnknown
				}
				if (*result.ExitCode == 0) != (action == "") {
					return Status{}, false, ErrUnknown
				}
				after, err := c.Action(ctx, "inspect", id, image)
				if err != nil {
					return Status{}, false, err
				}
				if after != s {
					return Status{}, false, ErrConflict
				}
				return after, *result.ExitCode == 11 || *result.ExitCode == 14, nil
			default:
				return Status{}, false, ErrUnhealthy
			}
		}
		select {
		case <-ctx.Done():
			return Status{}, false, ErrUnknown
		case <-time.After(250 * time.Millisecond):
		}
	}
}

// Context dispatches one private bind or only verifies existing state.
// The in-container probe requires a second read after a successful bind.
func (c Controller) Context(ctx context.Context, id, generation, session, binding string, expires int64, create bool) error {
	if !hash.MatchString(generation) || !regexp.MustCompile("^[a-f0-9]{32}$").MatchString(session) || !hash.MatchString(binding) || expires <= time.Now().Unix() {
		return ErrInvalid
	}
	action := "observe"
	if create {
		action = "bind"
	}
	payload, err := json.Marshal(map[string]any{"protocol": 1, "session": session, "binding": binding, "expires": expires, "action": action})
	if err != nil {
		return ErrInvalid
	}
	_, _, err = c.runProbe(ctx, id, QualifiedImage, generation, string(payload))
	return err
}
