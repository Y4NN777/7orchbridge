// Package bridge is the local orchestration client. Each private socket is
// pre-bound by an administrator to one subject and grant. Never pass the
// socket to an agent or expose it through a shared workspace.
package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"regexp"
	"time"
)

var (
	ErrInvalid     = errors.New("invalid")
	ErrDenied      = errors.New("unauthorized")
	ErrConflict    = errors.New("conflict")
	ErrUnavailable = errors.New("unavailable")
	ErrUnknown     = errors.New("unknown")
	sessionID      = regexp.MustCompile("^[a-f0-9]{32}$")
)

type Session struct {
	Delegation bool   `json:"delegation,omitempty"`
	Grant      string `json:"grant"`
	Agent      string `json:"agent"`
	Assignment string `json:"assignment"`
	Mission    string `json:"mission"`
	Revision   int64  `json:"revision"`
	Instance   string `json:"instance"`
	Generation string `json:"generation"`
	Version    int    `json:"version"`
	ID         string `json:"session"`
	Bound      bool   `json:"bound"`
	Expires    int64  `json:"expires"`
}

type Client struct{ http *http.Client }

func New(socket string) (*Client, error) {
	if !filepath.IsAbs(socket) || filepath.Clean(socket) != socket {
		return nil, ErrInvalid
	}
	transport := &http.Transport{DisableKeepAlives: true, MaxResponseHeaderBytes: 4096, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}}
	return &Client{http: &http.Client{Transport: transport, Timeout: 50 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// Open reserves and creates once. After an uncertain response use Observe.
func (c *Client) Open(ctx context.Context) (Session, error) {
	return c.session(ctx, http.MethodPost, "/v1/sessions")
}
func (c *Client) Observe(ctx context.Context) (Session, error) {
	return c.session(ctx, http.MethodGet, "/v1/sessions/current")
}
func (c *Client) session(ctx context.Context, method, path string) (Session, error) {
	var zero Session
	req, e := http.NewRequestWithContext(ctx, method, "http://bridge"+path, nil)
	if e != nil {
		return zero, ErrInvalid
	}
	res, e := c.http.Do(req)
	if e != nil {
		if method == http.MethodPost {
			return zero, ErrUnknown
		}
		return zero, ErrUnavailable
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 200:
	case 403:
		return zero, ErrDenied
	case 409:
		return zero, ErrConflict
	case 503:
		return zero, ErrUnavailable
	default:
		return zero, ErrUnknown
	}
	raw, e := io.ReadAll(io.LimitReader(res.Body, 4097))
	if e != nil {
		return zero, ErrUnknown
	}
	var result Session
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if len(raw) > 4096 || dec.Decode(&result) != nil || dec.Decode(new(any)) != io.EOF || result.Grant == "" || result.Agent == "" || result.Assignment == "" || result.Mission == "" || result.Revision < 0 || result.Instance == "" || !regexp.MustCompile("^[a-f0-9]{64}$").MatchString(result.Generation) || result.Version != 1 || !result.Bound || !sessionID.MatchString(result.ID) || result.Expires <= time.Now().Unix() {
		return zero, ErrInvalid
	}
	return result, nil
}
