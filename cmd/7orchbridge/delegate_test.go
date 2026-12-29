package main

import (
	"context"
	"github.com/Y4NN777/7orchbridge/internal/adapters/docker"
	"github.com/Y4NN777/7orchbridge/internal/application"
	"github.com/Y4NN777/7orchbridge/internal/domain"
	"github.com/Y4NN777/7orchbridge/internal/store"
	bridge "github.com/Y4NN777/7orchbridge/sdk/go"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestExactDelegationInput(t *testing.T) {
	valid := `{"version":1,"mode":"A","capability":"agent.delegate","session":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","operation":"op","message":"Review","deadline":4102444800}`
	if _, e := decodeDelegation(strings.NewReader(valid)); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{
		valid + strings.Repeat(" ", 32769) + "{}",
		strings.Replace(valid, `"message":`, `"message":"Changed","message":`, 1),
		strings.Replace(valid, `"message":`, `"MESSAGE":`, 1),
	} {
		if _, e := decodeDelegation(strings.NewReader(bad)); e != docker.ErrInvalid {
			t.Errorf("accepted ambiguous input of %d bytes", len(bad))
		}
	}
}

type auxiliaryFixture struct{ calls atomic.Int32 }

func (f *auxiliaryFixture) Delegate(ctx context.Context, id, gen string, req domain.Delegation) ([]byte, error) {
	f.calls.Add(1)
	return []byte("Observation"), nil
}

func TestDelegateSocket(t *testing.T) {
	ctx := context.Background()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".local", "state", "7orchbridge")
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(filepath.Join(dir, "bridge.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a := store.Subject{Agent: "agent", Assignment: "task", Mission: "m", Revision: 1, Instance: "lab", Generation: strings.Repeat("a", 64)}
	until := time.Now().Add(time.Hour)
	if e = db.Issue(ctx, store.Grant{ID: "g", Subject: a, Expires: until, Calls: []store.Scope{application.DelegateScope("Review")}}); e != nil {
		t.Fatal(e)
	}
	id, e := db.ReserveSession(ctx, a, "g")
	if e != nil {
		t.Fatal(e)
	}
	if e = db.ConfirmSession(ctx, a, id); e != nil {
		t.Fatal(e)
	}
	socket := filepath.Join(home, "s")
	l, e := net.Listen("unix", socket)
	if e != nil {
		t.Fatal(e)
	}
	host := new(auxiliaryFixture)
	scope := []string{"lab", a.Generation, "g", "agent", "task", "m", "1"}
	server := http.Server{Handler: serveDelegations(scope, true, operationHandler(scope, http.NotFoundHandler()), host)}
	go server.Serve(l)
	defer server.Close()
	client, e := bridge.New(socket)
	if e != nil {
		t.Fatal(e)
	}
	session := bridge.Session{Version: 1, Bound: true, ID: id, Delegation: true, Revision: 1, Expires: until.Unix()}
	deadline := time.Now().Add(40 * time.Second)
	if _, e = client.Delegate(ctx, session, "op", "other", deadline); e != bridge.ErrDenied || host.calls.Load() != 0 {
		t.Fatal(e)
	}
	for range 2 {
		result, e := client.Delegate(ctx, session, "op", "Review", deadline)
		if e != nil || result.Response != "Observation" || result.State != "completed" || host.calls.Load() != 1 {
			t.Fatal(e, result.State)
		}
	}
	events, e := client.Events(ctx, id, 0, 5)
	if e != nil || len(events.Events) != 2 || events.Events[1].State != "completed" {
		t.Fatal(e, events)
	}
}
