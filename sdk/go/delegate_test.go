package bridge

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type routeFunc func(*http.Request) (*http.Response, error)

func (f routeFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDelegate(t *testing.T) {
	s := Session{ID: strings.Repeat("a", 32), Bound: true, Revision: 2, Version: 1, Expires: 4102444800}
	deadline := time.Now().Add(40 * time.Second)
	response := "Résumé"
	out := DelegateResult{Version: 1, ID: "op", Session: s.ID, Revision: 2, State: "completed", Response: response, Size: len(response), MIME: "text/plain; charset=utf-8", Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(response))), Input: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(`{"message":"Review"}`)))}
	calls := 0
	c := Client{&http.Client{Transport: routeFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "POST" || r.URL.Path != "/v1/delegations" {
			t.Fatal("unexpected route")
		}
		w := httptest.NewRecorder()
		json.NewEncoder(w).Encode(out)
		return w.Result(), nil
	})}}
	call := func() (DelegateResult, error) { return c.Delegate(context.Background(), s, "op", "Review", deadline) }
	if _, e := call(); e != ErrDenied || calls != 0 {
		t.Fatal(e)
	}
	s.Delegation = true
	if r, e := call(); e != nil || r != out {
		t.Fatal(r, e)
	}
	out.Response = "changed"
	if _, e := call(); e != ErrInvalid {
		t.Fatal(e)
	}
	out.State = "unknown"
	if _, e := call(); e != ErrInvalid {
		t.Fatal(e)
	}
}
