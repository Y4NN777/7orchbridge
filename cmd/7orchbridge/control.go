package main

import (
	"context"
	"github.com/Y4NN777/7orchbridge/internal/adapters/docker"
	"github.com/Y4NN777/7orchbridge/internal/store"
	bridge "github.com/Y4NN777/7orchbridge/sdk/go"
	"os"
	"path/filepath"
	"strconv"
)

func controlCommand(ctx context.Context, dir, id string, args []string, cancel bool) (any, error) {
	if len(args) != 8 {
		return nil, docker.ErrInvalid
	}
	rev, e := strconv.ParseInt(args[5], 10, 64)
	if e != nil || rev < 0 || strconv.FormatInt(rev, 10) != args[5] {
		return nil, docker.ErrInvalid
	}
	a := store.Subject{Agent: args[2], Assignment: args[3], Mission: args[4], Revision: rev, Instance: id, Generation: args[0]}
	path := filepath.Join(dir, "bridge.db")
	if st, e := os.Lstat(path); e != nil || !st.Mode().IsRegular() {
		return nil, docker.ErrUnavailable
	}
	db, e := store.Open(path)
	if e != nil {
		return nil, docker.ErrUnavailable
	}
	defer db.Close()
	grant, session, operation := args[1], args[6], args[7]
	actual, _, bound, e := db.LookupSession(ctx, a, grant)
	if e != nil || !bound || session != actual {
		return nil, store.ErrDenied
	}
	// Missing and terminal operations must never compete with dispatch.
	snapshot, err := db.Control(ctx, a, grant, operation, store.Observe)
	if err == store.ErrDenied {
		return nil, err
	}
	if err != nil {
		return nil, docker.ErrUnavailable
	}
	if snapshot.State != "dispatching" && snapshot.State != "cancel_requested" {
		return bridge.OperationStatus{Version: 1, Session: session, ID: snapshot.ID, State: snapshot.State, Deadline: snapshot.Deadline}, nil
	}
	action := store.Observe
	// A live dispatcher holds this lock until its terminal event commits.
	unlock, e := lockInstance(dir, id)
	if e == nil {
		defer unlock()
		action = store.RecoverOrphan
	} else if e != docker.ErrConflict {
		return nil, e
	} else if cancel && snapshot.Scope.Mode == "A" {
		return nil, store.ErrDenied
	} else if cancel {
		action = store.RequestCancel
	}
	op, e := db.Control(ctx, a, grant, operation, action)
	if e == store.ErrDenied {
		return nil, e
	}
	if e != nil {
		return nil, docker.ErrUnavailable
	}
	if action == store.RequestCancel && op.State == "cancel_requested" {
		err := docker.Local().Signal(ctx, id, a.Generation, session, operation)
		op, e = db.Control(ctx, a, grant, operation, store.Observe)
		if e != nil {
			return nil, store.ErrDenied
		}
		if err != nil && op.State == "cancel_requested" {
			return nil, docker.ErrUnknown
		}
	}
	return bridge.OperationStatus{Version: 1, Session: session, ID: op.ID, State: op.State, Deadline: op.Deadline}, nil
}
