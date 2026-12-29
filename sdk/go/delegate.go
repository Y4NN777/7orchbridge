package bridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/Y4NN777/7orchbridge/internal/domain"
	"io"
	"net/http"
	"regexp"
	"time"
)

type DelegateRequest struct {
	Version    int    `json:"version"`
	Session    string `json:"session"`
	Operation  string `json:"operation"`
	Mode       string `json:"mode"`
	Capability string `json:"capability"`
	Message    string `json:"message"`
	Deadline   int64  `json:"deadline"`
}

func (r DelegateRequest) Valid() bool {
	return r.Version == 1 && r.Mode == "A" && r.Capability == "agent.delegate" && sessionID.MatchString(r.Session) && regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$").MatchString(r.Operation) && domain.ValidText(r.Message, 4096) && r.Deadline > 0
}

type DelegateResult struct {
	Version  int    `json:"version"`
	Session  string `json:"session"`
	ID       string `json:"operation"`
	Revision int64  `json:"revision"`
	Input    string `json:"input_digest"`
	State    string `json:"state"`
	Digest   string `json:"digest"`
	MIME     string `json:"mime"`
	Size     int    `json:"size"`
	Response string `json:"response"`
}

func (c *Client) Delegate(ctx context.Context, s Session, id, message string, deadline time.Time) (DelegateResult, error) {
	var zero DelegateResult
	if !s.Delegation {
		return zero, ErrDenied
	}
	r := DelegateRequest{1, s.ID, id, "A", "agent.delegate", message, deadline.Unix()}
	if !r.Valid() || !s.Bound || s.Version != 1 || r.Deadline > s.Expires {
		return zero, ErrInvalid
	}
	body, _ := json.Marshal(r)
	req, e := http.NewRequestWithContext(ctx, "POST", "http://bridge/v1/delegations", bytes.NewReader(body))
	if e != nil {
		return zero, ErrInvalid
	}
	req.Header.Set("Content-Type", "application/json")
	res, e := c.http.Do(req)
	if e != nil {
		return zero, ErrUnknown
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 200:
	case 400:
		return zero, ErrInvalid
	case 403:
		return zero, ErrDenied
	case 409:
		return zero, ErrConflict
	default:
		return zero, ErrUnknown
	}
	raw, e := io.ReadAll(io.LimitReader(res.Body, 400001))
	if e != nil || len(raw) > 400000 {
		return zero, ErrUnknown
	}
	var out DelegateResult
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	input, _ := json.Marshal(map[string]string{"message": message})
	if dec.Decode(&out) != nil || dec.Decode(new(any)) != io.EOF || out.Version != 1 || out.ID != id || out.Session != s.ID || out.Revision != s.Revision || out.Input != fmt.Sprintf("sha256:%x", sha256.Sum256(input)) {
		return zero, ErrInvalid
	}
	switch out.State {
	case "completed":
		if !domain.ValidText(out.Response, 65536) || out.Size != len(out.Response) || out.MIME != "text/plain; charset=utf-8" || out.Digest != fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(out.Response))) {
			return zero, ErrInvalid
		}
	case "unknown", "dispatching", "failed":
		if out.Response != "" || out.Size != 0 || out.Digest != "" || out.MIME != "" {
			return zero, ErrInvalid
		}
	default:
		return zero, ErrInvalid
	}
	return out, nil
}
