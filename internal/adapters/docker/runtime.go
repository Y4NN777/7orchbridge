// Package docker controls dedicated offline Agent Zero instances through
// the local Docker Engine API. It is an administrator-only adapter.
package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"
	"time"

	"github.com/Y4NN777/7orchbridge/assets"
)

// QualifiedImage pins the linux/amd64 candidate paired with discovery v1.
const QualifiedImage = "agent0ai/agent-zero@sha256:28a9a19e3168d44d53c78fb1a6c7cf086c9e7d6d621d906660d5ec1170d065c1"

const owner = "dev.7orchbridge.instance"

var (
	ErrInvalid     = errors.New("invalid")
	ErrUnavailable = errors.New("unavailable")
	ErrConflict    = errors.New("conflict")
	ErrUnknown     = errors.New("unknown")
	key            = regexp.MustCompile("^[a-z][a-z0-9-]{0,39}$")
	hash           = regexp.MustCompile("^[0-9a-f]{64}$")
)

type Controller struct{ Client *http.Client }
type Status struct {
	Version    int    `json:"version"`
	ID         string `json:"instance"`
	Generation string `json:"generation"`
	Image      string `json:"image"`
	Running    bool   `json:"running"`
}

func Local() Controller {
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", "/var/run/docker.sock")
	}}
	return Controller{Client: &http.Client{Transport: tr, Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (c Controller) call(ctx context.Context, method, path string, payload, dest any) error {
	var b bytes.Buffer
	contentType := "application/json"
	if archive, ok := payload.([]byte); ok {
		b.Write(archive)
		contentType = "application/x-tar"
	} else if payload != nil {
		if json.NewEncoder(&b).Encode(payload) != nil {
			return ErrInvalid
		}
	}
	req, e := http.NewRequestWithContext(ctx, method, "http://localhost/v1.44"+path, &b)
	if e != nil {
		return ErrInvalid
	}
	req.Header.Set("Content-Type", contentType)
	res, e := c.Client.Do(req)
	if e != nil {
		if method != "GET" {
			return ErrUnknown
		}
		return ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == 409 {
		return ErrConflict
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		if method != "GET" && res.StatusCode >= 500 {
			return ErrUnknown
		}
		return ErrUnavailable
	}
	if dest == nil {
		return nil
	}
	raw, e := io.ReadAll(io.LimitReader(res.Body, 1<<20+1))
	if e != nil || len(raw) > 1<<20 || json.Unmarshal(raw, dest) != nil {
		if method != "GET" {
			return ErrUnknown
		}
		return ErrUnavailable
	}
	return nil
}
func (c Controller) inspect(ctx context.Context, id, image, ref string) (Status, error) {
	var d struct {
		ID, Name string
		Config   struct {
			Image  string
			Labels map[string]string
		}
		HostConfig struct {
			Privileged                  bool
			NetworkMode                 string
			PortBindings                map[string]any
			Memory, NanoCPUs, PidsLimit int64
		}
		Mounts []struct{ Type, Destination string }
		State  struct{ Running bool }
	}
	if e := c.call(ctx, "GET", "/containers/"+ref+"/json", nil, &d); e != nil {
		return Status{}, e
	}
	h := d.HostConfig
	if !hash.MatchString(d.ID) || d.Name != "/7orchbridge-"+id || d.Config.Labels[owner] != id || d.Config.Image != image || h.Privileged || h.NetworkMode != "none" || len(h.PortBindings) != 0 || h.Memory != 3<<30 || h.NanoCPUs != 1e9 || h.PidsLimit != 384 || len(d.Mounts) != 1 || d.Mounts[0].Type != "volume" || d.Mounts[0].Destination != "/a0/usr" {
		return Status{}, ErrConflict
	}
	return Status{1, id, d.ID, image, d.State.Running}, nil
}
func (c Controller) Action(ctx context.Context, action, id, image string) (Status, error) {
	if !key.MatchString(id) || image != QualifiedImage {
		return Status{}, ErrInvalid
	}
	name := "7orchbridge-" + id
	if action == "install" {
		bundle, err := assets.Bundle()
		if err != nil {
			return Status{}, ErrUnavailable
		}
		// An anonymous volume cannot silently reuse another instance's state.
		body := map[string]any{"Image": image, "Labels": map[string]string{owner: id}, "Volumes": map[string]any{"/a0/usr": struct{}{}}, "HostConfig": map[string]any{"NetworkMode": "none", "Memory": 3 << 30, "NanoCPUs": 1e9, "PidsLimit": 384, "LogConfig": map[string]any{"Type": "json-file", "Config": map[string]string{"max-size": "10m", "max-file": "2"}}}}
		var created struct{ ID string }
		if e := c.call(ctx, "POST", "/containers/create?name="+name, body, &created); e != nil {
			return Status{}, e
		}
		if !hash.MatchString(created.ID) {
			return Status{}, ErrUnknown
		}
		state, err := c.inspect(ctx, id, image, created.ID)
		if err != nil || state.Generation != created.ID || state.Running {
			return Status{}, ErrUnknown
		}
		if err = c.call(ctx, "PUT", "/containers/"+created.ID+"/archive?path=/a0/usr&noOverwriteDirNonDir=true", bundle, nil); err != nil {
			return Status{}, ErrUnknown
		}
		return state, nil
	}
	if action == "doctor" {
		return c.doctor(ctx, id, image)
	}
	if action != "start" && action != "stop" && action != "inspect" {
		return Status{}, ErrInvalid
	}
	state, e := c.inspect(ctx, id, image, name)
	if e != nil || action == "inspect" || state.Running == (action == "start") {
		return state, e
	}
	if action == "start" {
		if err := c.verifyArchive(ctx, state); err != nil {
			return Status{}, err
		}
	}
	if e = c.call(ctx, "POST", "/containers/"+state.Generation+"/"+action, nil, nil); e != nil {
		return Status{}, e
	}
	after, e := c.inspect(ctx, id, image, state.Generation)
	if e != nil || after.Generation != state.Generation || after.Running != (action == "start") {
		return Status{}, ErrUnknown
	}
	return after, nil
}

func (c Controller) verifyArchive(ctx context.Context, state Status) error {
	return c.verifyRelease(ctx, state, false)
}
func (c Controller) verifyRelease(ctx context.Context, state Status, previous bool) error {
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost/v1.44/containers/"+state.Generation+"/archive?path=/a0/usr/plugins/orchbridge", nil)
	if err != nil {
		return ErrInvalid
	}
	res, err := c.Client.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || !assets.VerifyRelease(res.Body, previous) {
		return ErrConflict
	}

	return nil
}

// Restart targets the reviewed generation, never a name that can be rebound.
// A successful Docker restart is not an authenticated readiness observation.
func (c Controller) Restart(ctx context.Context, id, image, expected string) (Status, error) {
	if !hash.MatchString(expected) {
		return Status{}, ErrInvalid
	}
	state, err := c.Action(ctx, "inspect", id, image)
	if err != nil {
		return Status{}, err
	}
	if !state.Running || state.Generation != expected {
		return Status{}, ErrConflict
	}
	if err = c.verifyArchive(ctx, state); err != nil {
		return Status{}, err
	}
	if err = c.call(ctx, "POST", "/containers/"+expected+"/restart", nil, nil); err != nil {
		return Status{}, err
	}
	after, err := c.inspect(ctx, id, image, expected)
	if err != nil || !after.Running || after.Generation != expected {
		return Status{}, ErrUnknown
	}
	return after, nil
}

// SwitchPlugin accepts only the exact embedded source release on a stopped
// generation. It never starts the runtime or changes user configuration.
func (c Controller) SwitchPlugin(ctx context.Context, id, image, expected string, rollback bool) (Status, error) {
	if !hash.MatchString(expected) {
		return Status{}, ErrInvalid
	}
	s, e := c.Action(ctx, "inspect", id, image)
	if e != nil {
		return Status{}, e
	}
	if s.Running || s.Generation != expected {
		return Status{}, ErrConflict
	}
	if e = c.verifyRelease(ctx, s, !rollback); e != nil {
		return Status{}, e
	}
	bundle, e := assets.PluginBundle(rollback)
	if e != nil {
		return Status{}, ErrUnavailable
	}
	if e = c.call(ctx, "PUT", "/containers/"+expected+"/archive?path=/a0/usr&noOverwriteDirNonDir=true", bundle, nil); e != nil {
		return Status{}, ErrUnknown
	}
	if e = c.verifyRelease(ctx, s, rollback); e != nil {
		return Status{}, ErrUnknown
	}
	after, e := c.Action(ctx, "inspect", id, image)
	if e != nil || after != s {
		return Status{}, ErrUnknown
	}
	return after, nil
}
