package main

import (
	"context"
	"encoding/json"
	bridge "github.com/Y4NN777/7orchbridge/sdk/go"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"time"

	"github.com/Y4NN777/7orchbridge/internal/adapters/docker"
	"github.com/Y4NN777/7orchbridge/internal/application"
	"github.com/Y4NN777/7orchbridge/internal/store"
)

func sessionHandler(dispatch func(context.Context, bool) (any, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "bridge" || r.URL.RawQuery != "" || r.ContentLength != 0 || len(r.TransferEncoding) != 0 || r.URL.RawPath != "" {
			w.WriteHeader(400)
			return
		}
		create := r.Method == "POST" && r.URL.Path == "/v1/sessions"
		if !create && !(r.Method == "GET" && r.URL.Path == "/v1/sessions/current") {
			w.WriteHeader(404)
			return
		}
		out, e := dispatch(r.Context(), create)
		switch e {
		case nil:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(out)
		case store.ErrDenied:
			w.WriteHeader(403)
		case store.ErrConflict, docker.ErrConflict:
			w.WriteHeader(409)
		case docker.ErrUnavailable, docker.ErrUnhealthy:
			w.WriteHeader(503)
		default:
			w.WriteHeader(500)
		}
	})
}

// serveSession exposes only the fixed administrator-selected assignment.
// A private socket directory is the local OS access boundary.
func serveSession(args []string) error {
	enabled := len(args) == 8 && args[7] == "--enable-delegation"
	if enabled {
		args = args[:7]
	}
	if len(args) != 7 {
		return docker.ErrInvalid
	}
	dir, e := os.MkdirTemp("/tmp", "orchbridge-")
	if e != nil {
		return docker.ErrUnavailable
	}
	defer os.Remove(dir)
	socket := filepath.Join(dir, "session.sock")
	listener, e := net.Listen("unix", socket)
	if e != nil {
		return docker.ErrUnavailable
	}
	defer listener.Close()
	if os.Chmod(socket, 0600) != nil {
		return docker.ErrUnavailable
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	server := &http.Server{ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 50 * time.Second, IdleTimeout: 5 * time.Second, MaxHeaderBytes: 4096, Handler: delegationHandler(args, enabled, operationHandler(args, sessionHandler(func(ctx context.Context, create bool) (any, error) {
		action := "session-check"
		if create {
			action = "session-open"
		}
		out, e := run(ctx, append([]string{action}, args...))
		if session, ok := out.(application.SessionResult); ok && e == nil {
			session.Delegation = enabled
			return session, nil
		}
		return out, e
	})))}
	go func() { <-ctx.Done(); server.Close() }()
	if json.NewEncoder(os.Stdout).Encode(map[string]any{"version": 1, "socket": socket}) != nil {
		return docker.ErrUnavailable
	}
	if e = server.Serve(listener); e != http.ErrServerClosed {
		return docker.ErrUnavailable
	}
	return nil
}

var operationRoute = regexp.MustCompile("^/v1/operations/([a-zA-Z0-9][a-zA-Z0-9._-]{0,127})(/cancel)?$")

func operationHandler(scope []string, sessions http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if m := operationRoute.FindStringSubmatch(r.URL.Path); m != nil {
			method, verb := "GET", "session-status"
			if m[2] != "" {
				method, verb = "POST", "session-cancel"
			}
			if r.Method != method || r.Host != "bridge" || r.URL.RawQuery != "" || r.URL.RawPath != "" || r.ContentLength != 0 || len(r.TransferEncoding) != 0 || len(r.Header.Values("X-Bridge-Session")) != 1 {
				w.WriteHeader(400)
				return
			}
			args := append([]string{verb}, scope...)
			result, e := run(r.Context(), append(args, r.Header.Get("X-Bridge-Session"), m[1]))
			switch e {
			case nil:
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(result)
			case store.ErrDenied:
				w.WriteHeader(403)
			default:
				w.WriteHeader(503)
			}
			return
		}
		if r.URL.Path == "/v1/events" {
			q := r.URL.Query()
			if r.Method != "GET" || r.Host != "bridge" || r.ContentLength != 0 || r.URL.RawPath != "" || len(q) != 2 || q.Encode() != r.URL.RawQuery || len(q["after"]) != 1 || len(q["limit"]) != 1 {
				w.WriteHeader(400)
				return
			}
			args := append([]string{"session-events"}, scope...)
			result, e := run(r.Context(), append(args, q.Get("after"), q.Get("limit")))
			switch e {
			case nil:
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(result)
			case store.ErrConflict:
				w.WriteHeader(409)
			case store.ErrDenied:
				w.WriteHeader(403)
			case docker.ErrInvalid:
				w.WriteHeader(400)
			default:
				w.WriteHeader(503)
			}
			return
		}
		if r.URL.Path != "/v1/operations" {
			sessions.ServeHTTP(w, r)
			return
		}
		if r.Method != "POST" || r.Host != "bridge" || r.URL.RawQuery != "" || r.URL.RawPath != "" || r.ContentLength <= 0 || r.ContentLength > 4096 || r.Header.Get("Content-Type") != "application/json" {
			w.WriteHeader(400)
			return
		}
		var req bridge.CaptureRequest
		dec := json.NewDecoder(io.LimitReader(r.Body, 4097))
		dec.DisallowUnknownFields()
		if dec.Decode(&req) != nil || dec.Decode(new(any)) != io.EOF || !req.Valid() {
			w.WriteHeader(400)
			return
		}
		args := append([]string{"session-capture"}, scope...)
		result, e := run(r.Context(), append(args, req.Operation, req.Label, strconv.FormatInt(req.Deadline, 10), req.Session))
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
