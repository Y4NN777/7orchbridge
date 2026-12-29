package docker

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"github.com/Y4NN777/7orchbridge/assets"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOwnedInstance(t *testing.T) {
	image := QualifiedImage
	generation := strings.Repeat("b", 64)
	running, owned, intact := false, false, false
	writes := 0
	previous := false
	probe := strings.Repeat("d", 64)
	exitCode := 0
	probes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1.44/containers/" + generation + "/exec":
			var args struct {
				Cmd                        []string
				AttachStdout, AttachStderr bool
			}
			if json.NewDecoder(r.Body).Decode(&args) != nil || args.AttachStdout || args.AttachStderr || (len(args.Cmd) != 5 && len(args.Cmd) != 6) || !strings.Contains(args.Cmd[4], "runtime_matches()") {
				t.Error("unsafe probe")
			}
			probes++
			json.NewEncoder(w).Encode(map[string]string{"Id": probe})
			return
		case "/v1.44/exec/" + probe + "/start":
			w.WriteHeader(200)
			return
		case "/v1.44/exec/" + probe + "/json":
			json.NewEncoder(w).Encode(map[string]any{"ID": probe, "ContainerID": generation, "Running": false, "ExitCode": exitCode})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/archive") {
			if r.Method == "PUT" {
				expected, _ := assets.PluginBundle(!previous)
				got, _ := io.ReadAll(r.Body)
				if !bytes.Equal(got, expected) || running || r.URL.Query().Get("path") != "/a0/usr" {
					t.Error("invalid plugin write")
				}
				previous = !previous
				writes++
				return
			}
			if intact {
				data, _ := assets.PluginBundle(previous)
				r := tar.NewReader(bytes.NewReader(data))
				tw := tar.NewWriter(w)
				for {
					h, e := r.Next()
					if e != nil {
						break
					}
					h.Name = strings.TrimPrefix(h.Name, "plugins/")
					tw.WriteHeader(h)
					io.Copy(tw, r)
				}
				tw.Close()
			} else {
				w.Write([]byte("truncated"))
			}
			return
		}
		if r.Method == "POST" {
			writes++
			if r.URL.Path != "/v1.44/containers/"+generation+"/start" && r.URL.Path != "/v1.44/containers/"+generation+"/restart" {
				t.Error("unexpected mutation", r.URL.Path)
			}
			running = true
			w.WriteHeader(204)
			return
		}
		label := "foreign"
		if owned {
			label = "lab"
		}
		json.NewEncoder(w).Encode(map[string]any{"Id": generation, "Name": "/7orchbridge-lab", "Config": map[string]any{"Image": image, "Labels": map[string]string{owner: label}}, "State": map[string]bool{"Running": running}, "HostConfig": map[string]any{"NetworkMode": "none", "Memory": 3 << 30, "NanoCPUs": 1e9, "PidsLimit": 384}, "Mounts": []map[string]string{{"Type": "volume", "Destination": "/a0/usr"}}})
	}))
	defer server.Close()
	c := Controller{Client: &http.Client{Transport: redirect{server.URL}}}
	if _, e := c.Action(context.Background(), "start", "lab", image); e != ErrConflict || writes != 0 {
		t.Fatal("foreign container", e)
	}
	if _, e := c.Action(context.Background(), "install", "lab", "agent0ai/agent-zero:latest"); e != ErrInvalid {
		t.Fatal("floating tag")
	}
	owned = true
	if _, e := c.Action(context.Background(), "start", "lab", image); e != ErrConflict || writes != 0 {
		t.Fatal("incomplete plugin allowed", e)
	}
	intact = true
	for i := 0; i < 2; i++ {
		s, e := c.Action(context.Background(), "start", "lab", image)
		if e != nil || !s.Running || writes != 1 {
			t.Fatal(s, e, writes)
		}
	}
	if _, e := c.Restart(context.Background(), "lab", image, strings.Repeat("c", 64)); e != ErrConflict || writes != 1 {
		t.Fatal("stale generation", e, writes)
	}
	for _, v := range []struct {
		code int
		want string
	}{{0, ""}, {1, "unhealthy"}, {2, "incompatible"}} {
		exitCode = v.code
		_, e := c.Action(context.Background(), "doctor", "lab", image)
		if (e == nil && v.want != "") || (e != nil && e.Error() != v.want) {
			t.Fatal(v, e)
		}
	}
	if _, e := c.ProjectSetting(context.Background(), "lab", strings.Repeat("c", 64), nil); e != ErrConflict {
		t.Fatal(e)
	}
	if probes != 3 {
		t.Fatal(probes)
	}
	session := strings.Repeat("e", 32)
	binding := strings.Repeat("a", 64)
	exitCode = 11
	if e := c.Context(context.Background(), "lab", generation, session, binding, 4102444800, true); e != ErrUnknown {
		t.Fatal(e)
	}
	exitCode = 12
	if e := c.Context(context.Background(), "lab", generation, session, binding, 4102444800, true); e != nil {
		t.Fatal(e)
	}
	if e := c.Context(context.Background(), "lab", generation, session, binding, 1, false); e != ErrInvalid {
		t.Fatal(e)
	}
	for _, code := range []int{13, 14, 11} {
		exitCode = code
		got, err := c.LocalTextRoutes(context.Background(), "lab", generation)
		if code == 11 {
			if err != ErrUnknown {
				t.Fatal(err)
			}
		} else if err != nil || got != (code == 14) {
			t.Fatal(code, got, err)
		}
	}
	exitCode = 14
	if _, err := c.ProjectSetting(context.Background(), "lab", generation, nil); err != ErrUnknown {
		t.Fatal(err)
	}
	desired := true
	exitCode = 10
	if got, e := c.ProjectSetting(context.Background(), "lab", generation, &desired); e != nil || got {
		t.Fatal(got, e)
	}
	exitCode = 11
	if got, e := c.ProjectSetting(context.Background(), "lab", generation, nil); e != nil || !got {
		t.Fatal(got, e)
	}
	exitCode = 0
	if _, e := c.ProjectSetting(context.Background(), "lab", generation, &desired); e != ErrUnknown {
		t.Fatal(e)
	}
	intact = false
	if _, e := c.Restart(context.Background(), "lab", image, generation); e != ErrConflict || writes != 1 {
		t.Fatal("modified plugin", e, writes)
	}
	intact = true
	s, e := c.Restart(context.Background(), "lab", image, generation)
	if e != nil || !s.Running || s.Generation != generation || writes != 2 {
		t.Fatal(s, e, writes)
	}

	stage := func(rollback bool, want error) {
		t.Helper()
		_, e := c.SwitchPlugin(context.Background(), "lab", image, generation, rollback)
		if e != want {
			t.Fatal(e, want)
		}
	}
	stage(true, ErrConflict)
	running = false
	stage(false, ErrConflict)
	stage(true, nil)
	stage(false, nil)
	if previous || writes != 4 {
		t.Fatal(previous, writes)
	}
}

type redirect struct{ url string }

func (d redirect) RoundTrip(r *http.Request) (*http.Response, error) {
	copy := r.Clone(r.Context())
	copy.URL.Host = strings.TrimPrefix(d.url, "http://")
	return http.DefaultTransport.RoundTrip(copy)
}

func TestInstallGenerationMismatch(t *testing.T) {
	image := QualifiedImage
	created := strings.Repeat("b", 64)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var body struct {
				Image      string
				HostConfig struct{ NetworkMode string }
				Volumes    map[string]any
			}
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.Image != image || body.HostConfig.NetworkMode != "none" || body.Volumes["/a0/usr"] == nil || r.URL.Query().Get("name") != "7orchbridge-lab" {
				t.Error("unsafe create")
			}
			json.NewEncoder(w).Encode(map[string]string{"Id": created})
			return
		}
		if r.URL.Path != "/v1.44/containers/"+created+"/json" {
			t.Error("wrong reference")
		}
		json.NewEncoder(w).Encode(map[string]any{"Id": strings.Repeat("c", 64), "Name": "/7orchbridge-lab", "Config": map[string]any{"Image": image, "Labels": map[string]string{owner: "lab"}}, "HostConfig": map[string]any{"NetworkMode": "none", "Memory": 3 << 30, "NanoCPUs": 1e9, "PidsLimit": 384}, "Mounts": []map[string]string{{"Type": "volume", "Destination": "/a0/usr"}}})
	}))
	defer server.Close()
	c := Controller{Client: &http.Client{Transport: redirect{server.URL}}}
	if _, err := c.Action(context.Background(), "install", "lab", image); err != ErrUnknown {
		t.Fatalf("uncertain installation returned %v", err)
	}
}

func TestInstallStagesOnlyOnNewVolume(t *testing.T) {
	image := QualifiedImage
	created := strings.Repeat("b", 64)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			json.NewEncoder(w).Encode(map[string]string{"Id": created})
		case "GET":
			json.NewEncoder(w).Encode(map[string]any{"Id": created, "Name": "/7orchbridge-lab", "Config": map[string]any{"Image": image, "Labels": map[string]string{owner: "lab"}}, "HostConfig": map[string]any{"NetworkMode": "none", "Memory": 3 << 30, "NanoCPUs": 1e9, "PidsLimit": 384}, "Mounts": []map[string]string{{"Type": "volume", "Destination": "/a0/usr"}}})
		case "PUT":
			if r.URL.Path != "/v1.44/containers/"+created+"/archive" || r.URL.Query().Get("path") != "/a0/usr" || r.Header.Get("Content-Type") != "application/x-tar" || r.ContentLength <= 0 {
				t.Error("incorrect staging request")
			}
			w.WriteHeader(500)
		default:
			t.Error("unexpected action")
		}
	}))
	defer server.Close()
	c := Controller{Client: &http.Client{Transport: redirect{server.URL}}}
	if _, err := c.Action(context.Background(), "install", "lab", image); err != ErrUnknown {
		t.Fatalf("failed staging returned %v", err)
	}
}

func TestUnpairedImage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("engine contacted for unsupported release")
		w.WriteHeader(400)
	}))
	defer server.Close()
	c := Controller{Client: &http.Client{Transport: redirect{server.URL}}}
	if _, err := c.Action(context.Background(), "install", "lab", "agent0ai/agent-zero@sha256:"+strings.Repeat("f", 64)); err != ErrInvalid {
		t.Fatal(err)
	}
}

func TestRecoverEmptyInstall(t *testing.T) {
	id := strings.Repeat("b", 64)
	empty := false
	writes := 0
	state := "created"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PUT" {
			if r.URL.Path != "/v1.44/containers/"+id+"/archive" || r.URL.Query().Get("path") != "/a0/usr" {
				t.Error("target")
			}
			writes++
			return
		}
		if r.Method != "GET" {
			t.Error("unexpected change")
			return
		}
		if strings.HasSuffix(r.URL.Path, "/archive") {
			tw := tar.NewWriter(w)
			tw.WriteHeader(&tar.Header{Name: "usr/", Typeflag: tar.TypeDir})
			if !empty {
				tw.WriteHeader(&tar.Header{Name: "usr/existing", Typeflag: tar.TypeReg})
			}
			tw.Close()
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"Id": id, "Name": "/7orchbridge-lab", "State": map[string]any{"Status": state}, "Config": map[string]any{"Image": QualifiedImage, "Labels": map[string]string{owner: "lab"}}, "HostConfig": map[string]any{"NetworkMode": "none", "Memory": 3 << 30, "NanoCPUs": 1e9, "PidsLimit": 384}, "Mounts": []map[string]string{{"Type": "volume", "Destination": "/a0/usr"}}})
	}))
	defer server.Close()
	c := Controller{Client: &http.Client{Transport: redirect{server.URL}}}
	attempt := func(expected string, want error, n int) {
		t.Helper()
		_, err := c.Recover(context.Background(), "lab", QualifiedImage, expected)
		if err != want || writes != n {
			t.Fatalf("%v %d", err, writes)
		}
	}
	attempt(id, ErrConflict, 0)
	empty = true
	attempt(strings.Repeat("c", 64), ErrConflict, 0)
	state = "exited"
	attempt(id, ErrConflict, 0)
	state = "created"
	attempt(id, nil, 1)
}
