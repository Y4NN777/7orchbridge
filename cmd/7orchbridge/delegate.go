package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"unicode/utf8"

	"github.com/Y4NN777/7orchbridge/internal/adapters/docker"
	"github.com/Y4NN777/7orchbridge/internal/application"
	"github.com/Y4NN777/7orchbridge/internal/store"
	bridge "github.com/Y4NN777/7orchbridge/sdk/go"
)

func decodeDelegation(reader io.Reader) (bridge.DelegateRequest, error) {
	var req bridge.DelegateRequest
	raw, e := io.ReadAll(io.LimitReader(reader, 32769))
	if e != nil || len(raw) > 32768 || !utf8.Valid(raw) {
		return req, docker.ErrInvalid
	}
	// encoding/json otherwise accepts duplicate keys and case aliases.
	fields := map[string]any{"version": &req.Version, "session": &req.Session, "operation": &req.Operation, "mode": &req.Mode, "capability": &req.Capability, "message": &req.Message, "deadline": &req.Deadline}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if start, e := dec.Token(); e != nil || start != json.Delim('{') {
		return bridge.DelegateRequest{}, docker.ErrInvalid
	}
	for dec.More() {
		token, e := dec.Token()
		key, ok := token.(string)
		if e != nil || !ok || fields[key] == nil || dec.Decode(fields[key]) != nil {
			return bridge.DelegateRequest{}, docker.ErrInvalid
		}
		delete(fields, key)
	}
	if end, e := dec.Token(); e != nil || end != json.Delim('}') || len(fields) != 0 || dec.Decode(new(any)) != io.EOF || !req.Valid() {
		return bridge.DelegateRequest{}, docker.ErrInvalid
	}
	return req, nil
}

// Only the administrator can select a delegation-enabled server. Worker
// input cannot select an instance, grant, model, profile or endpoint.
func delegationHandler(scope []string, enabled bool, next http.Handler) http.Handler {
	return serveDelegations(scope, enabled, next, docker.Local())
}

func serveDelegations(scope []string, enabled bool, next http.Handler, host application.Delegator) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/delegations" {
			next.ServeHTTP(w, r)
			return
		}
		if !enabled {
			w.WriteHeader(403)
			return
		}
		if r.Method != "POST" || r.Host != "bridge" || r.URL.RawQuery != "" || r.URL.RawPath != "" || r.ContentLength <= 0 || r.ContentLength > 32768 || r.Header.Get("Content-Type") != "application/json" {
			w.WriteHeader(400)
			return
		}
		req, e := decodeDelegation(r.Body)
		if e != nil {
			w.WriteHeader(400)
			return
		}
		result, e := delegateCommand(r.Context(), scope, req, host)
		switch e {
		case nil:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(result)
		case store.ErrDenied:
			w.WriteHeader(403)
		case store.ErrConflict, docker.ErrConflict:
			w.WriteHeader(409)
		default:
			w.WriteHeader(500)
		}
	})
}

func delegateCommand(ctx context.Context, scope []string, req bridge.DelegateRequest, host application.Delegator) (any, error) {
	if len(scope) != 7 || !req.Valid() {
		return nil, docker.ErrInvalid
	}
	revision, e := strconv.ParseInt(scope[6], 10, 64)
	if e != nil || revision < 0 || strconv.FormatInt(revision, 10) != scope[6] {
		return nil, docker.ErrInvalid
	}
	home, e := os.UserHomeDir()
	if e != nil || !filepath.IsAbs(home) {
		return nil, docker.ErrUnavailable
	}
	dir := filepath.Join(home, ".local", "state", "7orchbridge")
	unlock, e := lockInstance(dir, scope[0])
	if e != nil {
		return nil, e
	}
	defer unlock()
	db, e := store.Open(filepath.Join(dir, "bridge.db"))
	if e != nil {
		return nil, docker.ErrUnavailable
	}
	defer db.Close()
	root := filepath.Join(dir, "artifacts")
	if e = os.Mkdir(root, 0700); e != nil && !os.IsExist(e) {
		return nil, docker.ErrUnavailable
	}
	a := store.Subject{Instance: scope[0], Generation: scope[1], Agent: scope[3], Assignment: scope[4], Mission: scope[5], Revision: revision}
	result, e := application.Delegate(ctx, db, host, root, a, scope[2], req.Session, req.Operation, req.Message, req.Deadline)
	switch e {
	case nil:
		return result, nil
	case store.ErrDenied, store.ErrConflict:
		return nil, e
	default:
		return nil, docker.ErrUnknown
	}
}
