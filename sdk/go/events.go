package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type OperationEvent struct {
	Sequence  int64  `json:"sequence"`
	Operation string `json:"operation"`
	State     string `json:"state"`
	Recorded  string `json:"recorded_utc"`
}
type EventPage struct {
	Version int              `json:"version"`
	Session string           `json:"session"`
	Events  []OperationEvent `json:"events"`
	Cursor  int64            `json:"cursor"`
	More    bool             `json:"more"`
}

// Events reads a bounded session page. ErrConflict requires an explicit
// resynchronization. No implicit rewind or new operation is performed.
func (c *Client) Events(ctx context.Context, session string, after int64, limit int) (EventPage, error) {
	var zero EventPage
	if !sessionID.MatchString(session) || after < 0 || limit < 1 || limit > 100 {
		return zero, ErrInvalid
	}
	req, e := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://bridge/v1/events?after=%d&limit=%d", after, limit), nil)
	if e != nil {
		return zero, ErrInvalid
	}
	res, e := c.http.Do(req)
	if e != nil {
		return zero, ErrUnavailable
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 200:
	case 403:
		return zero, ErrDenied
	case 409:
		return zero, ErrConflict
	default:
		return zero, ErrUnavailable
	}
	raw, e := io.ReadAll(io.LimitReader(res.Body, 32769))
	if e != nil || len(raw) > 32768 {
		return zero, ErrInvalid
	}
	var page EventPage
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&page) != nil || dec.Decode(new(any)) != io.EOF || page.Version != 1 || page.Session != session || page.Events == nil || len(page.Events) > limit || page.More && len(page.Events) != limit {
		return zero, ErrInvalid
	}
	for _, event := range page.Events {
		if event.Sequence <= after || event.Operation == "" || event.Recorded == "" {
			return zero, ErrInvalid
		}
		switch event.State {
		case "cancel_requested", "cancelled", "dispatching", "unknown", "completed", "failed":
		default:
			return zero, ErrInvalid
		}
		after = event.Sequence
	}
	if page.Cursor != after {
		return zero, ErrInvalid
	}
	return page, nil
}
