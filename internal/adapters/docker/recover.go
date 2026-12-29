package docker

import (
	"archive/tar"
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/Y4NN777/7orchbridge/assets"
)

// Recover completes an interrupted create only on a reviewed, never-started
// generation with an empty user directory. Requires exclusive operator access.
func (c Controller) Recover(ctx context.Context, id, image, expected string) (Status, error) {
	if !hash.MatchString(expected) {
		return Status{}, ErrInvalid
	}
	s, err := c.Action(ctx, "inspect", id, image)
	if err != nil {
		return Status{}, err
	}
	if s.Generation != expected || s.Running {
		return Status{}, ErrConflict
	}
	base := "/containers/" + expected
	var d struct {
		ID    string
		State struct{ Status string }
	}
	if err = c.call(ctx, "GET", base+"/json", nil, &d); err != nil {
		return Status{}, err
	}
	if d.ID != expected || d.State.Status != "created" {
		return Status{}, ErrConflict
	}
	target := base + "/archive?path=/a0/usr"
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost/v1.44"+target, nil)
	if err != nil {
		return Status{}, ErrInvalid
	}
	res, err := c.Client.Do(req)
	if err != nil {
		return Status{}, ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return Status{}, ErrConflict
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 16385))
	if err != nil || len(raw) > 16384 {
		return Status{}, ErrConflict
	}
	r := tar.NewReader(bytes.NewReader(raw))
	h, err := r.Next()
	if err != nil || h.Name != "usr/" || h.Typeflag != tar.TypeDir {
		return Status{}, ErrConflict
	}
	if _, err = r.Next(); err != io.EOF {
		return Status{}, ErrConflict
	}
	bundle, err := assets.Bundle()
	if err != nil {
		return Status{}, ErrUnavailable
	}
	if err = c.call(ctx, "PUT", target+"&noOverwriteDirNonDir=true", bundle, nil); err != nil {
		return Status{}, ErrUnknown
	}
	return s, nil
}
