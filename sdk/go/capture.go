package bridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"io"
	"net/http"
	"regexp"
	"time"
)

type CaptureRequest struct {
	Version    int    `json:"version"`
	Session    string `json:"session"`
	Operation  string `json:"operation"`
	Mode       string `json:"mode"`
	Capability string `json:"capability"`
	Label      string `json:"label"`
	Deadline   int64  `json:"deadline"`
}

func (r CaptureRequest) Valid() bool {
	return r.Version == 1 && r.Mode == "B" && r.Capability == "browser.capture" && sessionID.MatchString(r.Session) && regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$").MatchString(r.Operation) && regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$").MatchString(r.Label) && r.Deadline > 0
}

type CaptureResult struct {
	Version  int    `json:"version"`
	Session  string `json:"session"`
	ID       string `json:"operation"`
	Revision int64  `json:"revision"`
	Input    string `json:"input_digest"`
	State    string `json:"state"`
	Digest   string `json:"digest"`
	MIME     string `json:"mime"`
	Size     int    `json:"size"`
	Data     []byte `json:"data"`
}

func (c *Client) Capture(ctx context.Context, s Session, id, label string, deadline time.Time) (CaptureResult, error) {
	var zero CaptureResult
	r := CaptureRequest{1, s.ID, id, "B", "browser.capture", label, deadline.Unix()}
	if !r.Valid() || !s.Bound || s.Version != 1 || r.Deadline > s.Expires {
		return zero, ErrInvalid
	}
	body, _ := json.Marshal(r)
	req, e := http.NewRequestWithContext(ctx, "POST", "http://bridge/v1/operations", bytes.NewReader(body))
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
	case 403:
		return zero, ErrDenied
	case 409:
		return zero, ErrConflict
	case 400:
		return zero, ErrInvalid
	default:
		return zero, ErrUnknown
	}
	raw, e := io.ReadAll(io.LimitReader(res.Body, 1450001))
	if e != nil || len(raw) > 1450000 {
		return zero, ErrUnknown
	}
	var result CaptureResult
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	input, _ := json.Marshal(map[string]string{"label": label})
	if dec.Decode(&result) != nil || dec.Decode(new(any)) != io.EOF || result.Version != 1 || result.Session != s.ID || result.ID != id || result.Revision != s.Revision || result.Input != fmt.Sprintf("sha256:%x", sha256.Sum256(input)) {
		return zero, ErrInvalid
	}
	switch result.State {
	case "completed":
		if result.MIME != "image/jpeg" || result.Size != len(result.Data) || result.Size > 1<<20 || result.Digest != fmt.Sprintf("sha256:%x", sha256.Sum256(result.Data)) {
			return zero, ErrInvalid
		}
		cfg, e := jpeg.DecodeConfig(bytes.NewReader(result.Data))
		if e != nil || cfg.Width < 512 || cfg.Height < 32 || cfg.Width > 4096 || cfg.Height > 4096 {
			return zero, ErrInvalid
		}
	case "cancel_requested", "cancelled", "failed", "unknown", "dispatching":
		if result.Size != 0 || len(result.Data) != 0 || result.Digest != "" || result.MIME != "" {
			return zero, ErrInvalid
		}
	default:
		return zero, ErrInvalid
	}
	return result, nil
}
