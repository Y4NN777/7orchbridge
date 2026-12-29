package main

import (
	"context"
	"strconv"
	"time"

	"github.com/Y4NN777/7orchbridge/internal/adapters/docker"
	"github.com/Y4NN777/7orchbridge/internal/application"
	"github.com/Y4NN777/7orchbridge/internal/store"
)

type sessionHost interface {
	application.NativeContext
	Action(context.Context, string, string, string) (docker.Status, error)
}

// sessionCommand is local administration, never a worker authentication API.
func sessionCommand(ctx context.Context, path string, host sessionHost, verb, id string, args []string) (any, error) {
	issue := verb == "session-issue"
	if issue && (len(args) < 10 || (len(args)-7)%3 != 0 || len(args) > 103) || !issue && len(args) != 6 {
		return nil, docker.ErrInvalid
	}
	revision, e := strconv.ParseInt(args[5], 10, 64)
	if e != nil || revision < 0 || strconv.FormatInt(revision, 10) != args[5] {
		return nil, docker.ErrInvalid
	}
	a := store.Subject{Agent: args[2], Assignment: args[3], Mission: args[4], Revision: revision, Instance: id, Generation: args[0]}
	grant := args[1]
	db, e := store.Open(path)
	if e != nil {
		return nil, docker.ErrUnavailable
	}
	defer db.Close()
	var out any
	if verb == "session-revoke" {
		e = db.RevokeSubject(ctx, a, grant)
		out = map[string]any{"version": 1, "revoked": true}
	} else {
		s, err := host.Action(ctx, "inspect", id, docker.QualifiedImage)
		if err != nil {
			return nil, err
		}
		if s.Generation != a.Generation {
			return nil, docker.ErrConflict
		}
		if !s.Running {
			return nil, docker.ErrUnhealthy
		}
		switch verb {
		case "session-issue":
			expiry, err := strconv.ParseInt(args[6], 10, 64)
			if err != nil {
				return nil, docker.ErrInvalid
			}
			g := store.Grant{ID: grant, Subject: a, Expires: time.Unix(expiry, 0)}
			for n := 7; n < len(args); n += 3 {
				g.Calls = append(g.Calls, store.Scope{Mode: args[n], Capability: args[n+1], Digest: args[n+2]})
			}
			e = db.Issue(ctx, g)
			out = map[string]any{"version": 1, "issued": true}
		case "session-open", "session-check":
			out, e = application.Session(ctx, db, host, a, grant, verb == "session-open")
		default:
			return nil, docker.ErrInvalid
		}
	}
	switch e {
	case nil:
		return out, nil
	case store.ErrDenied, store.ErrConflict, application.ErrUnknown:
		return nil, e
	default:
		return nil, docker.ErrUnknown
	}
}
