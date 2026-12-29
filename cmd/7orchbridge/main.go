package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/Y4NN777/7orchbridge/internal/adapters/docker"
)

func run(ctx context.Context, args []string) (any, error) {
	if len(args) < 3 {
		return nil, docker.ErrInvalid
	}
	home, e := os.UserHomeDir()
	if e != nil || !filepath.IsAbs(home) {
		return nil, docker.ErrUnavailable
	}
	dir := filepath.Join(home, ".local", "state", "7orchbridge")
	action, id := args[0], args[1]
	if action == "session-delegate" && len(args) == 9 && args[8] == "--enable-delegation" {
		req, err := decodeDelegation(os.Stdin)
		if err != nil {
			return nil, err
		}
		return delegateCommand(ctx, args[1:8], req, docker.Local())
	}
	if action == "session-status" || action == "session-cancel" {
		return controlCommand(ctx, dir, id, args[2:], action == "session-cancel")
	}
	if action == "session-events" {
		return eventCommand(ctx, filepath.Join(dir, "bridge.db"), id, args[2:])
	}
	unlock, e := lockInstance(dir, id)
	if e != nil {
		return nil, e
	}
	defer unlock()
	host := docker.Local()
	switch {
	case action == "session-capture":
		return captureCommand(ctx, dir, host, id, args[2:])
	case action == "session-issue" || action == "session-open" || action == "session-check" || action == "session-revoke":
		return sessionCommand(ctx, filepath.Join(dir, "bridge.db"), host, action, id, args[2:])
	case len(args) == 4 && (action == "upgrade-plugin" || action == "rollback-plugin"):
		return host.SwitchPlugin(ctx, id, args[2], args[3], action == "rollback-plugin")
	case action == "local-text-routes" && len(args) == 3:
		matched, err := host.LocalTextRoutes(ctx, id, args[2])
		if err != nil {
			return nil, err
		}
		return map[string]any{"version": 1, "global_text_routes_match": matched}, nil
	case action == "project-inheritance":
		return configure(ctx, filepath.Join(dir, "bridge.db"), host, id, args[2:])
	case len(args) == 4 && action == "recover-install":
		return host.Recover(ctx, id, args[2], args[3])
	case len(args) == 4 && action == "restart":
		return host.Restart(ctx, id, args[2], args[3])
	case len(args) == 3:
		return host.Action(ctx, action, id, args[2])
	default:
		return nil, docker.ErrInvalid
	}
}
func main() {
	if len(os.Args) > 1 && os.Args[1] == "serve-session" {
		if err := serveSession(os.Args[2:]); err != nil {
			json.NewEncoder(os.Stderr).Encode(map[string]any{"version": 1, "error": err.Error()})
			os.Exit(1)
		}
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	result, e := run(ctx, os.Args[1:])
	cancel()
	if e != nil {
		json.NewEncoder(os.Stderr).Encode(map[string]any{"version": 1, "error": e.Error()})
		os.Exit(1)
	}
	json.NewEncoder(os.Stdout).Encode(result)
}
