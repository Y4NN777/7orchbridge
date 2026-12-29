package bridge

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

func TestSessionClient(t *testing.T) {
	dir := t.TempDir()
	socket := filepath.Join(dir, "bridge.sock")
	l, e := net.Listen("unix", socket)
	if e != nil {
		t.Fatal(e)
	}
	replies := make(chan string, 3)
	calls := make(chan string, 3)
	server := http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls <- r.Method + " " + r.URL.Path
		fmt.Fprint(w, <-replies)
	})}
	go server.Serve(l)
	defer server.Close()
	client, e := New(socket)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	id := strings.Repeat("a", 32)
	valid := fmt.Sprintf(`{"version":1,"session":"%s","bound":true,"expires":4102444800,"grant":"g","agent":"worker","assignment":"a","mission":"m","revision":1,"instance":"lab","generation":"%s"}`, id, id+id)
	replies <- valid
	got, e := client.Open(ctx)
	if e != nil || got.ID != id || <-calls != "POST /v1/sessions" {
		t.Fatal(got, e)
	}
	replies <- valid
	got, e = client.Observe(ctx)
	if e != nil || got.ID != id || <-calls != "GET /v1/sessions/current" {
		t.Fatal(got, e)
	}
	replies <- strings.Replace(valid, "true", "false", 1)
	if _, e = client.Observe(ctx); e != ErrInvalid {
		t.Fatal(e)
	}
	if _, e = New("relative"); e != ErrInvalid {
		t.Fatal(e)
	}
}
