package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Y4NN777/7orchbridge/internal/store"
)

func TestPrivateSessionHandler(t *testing.T) {
	attempts := 0
	handler := sessionHandler(func(ctx context.Context, create bool) (any, error) {
		attempts++
		if create {
			return nil, store.ErrConflict
		}
		return nil, store.ErrDenied
	})
	for _, v := range []struct {
		method, path, body string
		code               int
	}{
		{"POST", "/v1/sessions", "", 409}, {"GET", "/v1/sessions/current", "", 403},
		{"POST", "/v1/sessions", "{}", 400}, {"GET", "/v1/sessions/current?agent=other", "", 400},
		{"POST", "/v1/instances/lab/actions", "", 404},
	} {
		r := httptest.NewRequest(v.method, v.path, strings.NewReader(v.body))
		r.Host = "bridge"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != v.code {
			t.Fatal(w.Code, v.code)
		}
	}
	if attempts != 2 {
		t.Fatal(attempts)
	}
	r := httptest.NewRequest(http.MethodPost, "http://other/v1/sessions", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 400 || attempts != 2 {
		t.Fatal("unexpected host")
	}
}

func TestDelegationOptIn(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		handler := delegationHandler(nil, enabled, nil)
		r := httptest.NewRequest("POST", "http://bridge/v1/delegations", strings.NewReader(`{"mode":"A","grant":"injected"}`))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if !enabled && w.Code != 403 || enabled && w.Code != 400 {
			t.Fatal(enabled, w.Code)
		}
	}
}
