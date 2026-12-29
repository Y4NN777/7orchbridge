package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
)

type OperationStatus struct {
	Version  int    `json:"version"`
	Session  string `json:"session"`
	ID       string `json:"operation"`
	State    string `json:"state"`
	Deadline int64  `json:"deadline"`
}

func (c *Client) Status(ctx context.Context, session, id string) (OperationStatus, error) {
	return c.control(ctx, session, id, false)
}
func (c *Client) Cancel(ctx context.Context, session, id string) (OperationStatus, error) {
	return c.control(ctx, session, id, true)
}
func (c *Client) control(ctx context.Context, session, id string, cancel bool) (OperationStatus, error) {
	var zero OperationStatus
	if !sessionID.MatchString(session) || !regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$").MatchString(id) {
		return zero, ErrInvalid
	}
	method, url := "GET", "http://bridge/v1/operations/"+id
	if cancel {
		method = "POST"
		url += "/cancel"
	}
	req, e := http.NewRequestWithContext(ctx, method, url, nil)
	if e != nil {
		return zero, ErrInvalid
	}
	req.Header.Set("X-Bridge-Session", session)
	res, e := c.http.Do(req)
	if e != nil {
		return zero, ErrUnknown
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 200:
	case 403:
		return zero, ErrDenied
	case 409:
		return zero, ErrConflict
	default:
		return zero, ErrUnknown
	}
	raw, e := io.ReadAll(io.LimitReader(res.Body, 4097))
	if e != nil || len(raw) > 4096 {
		return zero, ErrInvalid
	}
	var out OperationStatus
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&out) != nil || d.Decode(new(any)) != io.EOF || out.Version != 1 || out.Session != session || out.ID != id || out.Deadline <= 0 {
		return zero, ErrInvalid
	}
	switch out.State {
	case "dispatching", "cancel_requested", "cancelled", "failed", "completed", "unknown":
		return out, nil
	default:
		return zero, ErrInvalid
	}
}
