// Package assets bundles only the approved native discovery extension.
package assets

import (
	"archive/tar"
	"bytes"
	"embed"
	"io"
	"strings"
)

//go:embed native/agentzero/plugin.yaml native/agentzero/api/handshake.py schemas/discovery-v1.json previous
var files embed.FS

// Bundle builds a deterministic archive relative to the dedicated user volume.
func Bundle() ([]byte, error) {
	return PluginBundle(false)
}
func pluginRoot(previous bool) string {
	if previous {
		return "previous/"
	}
	return "native/agentzero/"
}
func PluginBundle(previous bool) ([]byte, error) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, name := range []string{"plugin.yaml", "api/handshake.py"} {
		data, err := files.ReadFile(pluginRoot(previous) + name)
		if err != nil {
			return nil, err
		}
		h := tar.Header{Name: "plugins/orchbridge/" + name, Typeflag: tar.TypeReg, Mode: 0644, Size: int64(len(data))}
		if err = w.WriteHeader(&h); err != nil {
			return nil, err
		}
		if _, err = w.Write(data); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// VerifyPlugin checks both regular files in a Docker archive of orchbridge/.
// Additional Python bytecode is allowed after the first startup.
func VerifyPlugin(input io.Reader) bool {
	return VerifyRelease(input, false)
}
func VerifyRelease(input io.Reader, previous bool) bool {
	r := tar.NewReader(io.LimitReader(input, 1<<20))
	seen := map[string]bool{}
	for {
		h, err := r.Next()
		if err == io.EOF {
			return len(seen) == 2
		}
		if err != nil {
			return false
		}
		name := strings.TrimPrefix(h.Name, "orchbridge/")
		if name == h.Name {
			return false
		}
		if name != "plugin.yaml" && name != "api/handshake.py" {
			if h.Typeflag == tar.TypeDir || (h.Typeflag == tar.TypeReg && strings.HasPrefix(name, "api/__pycache__/") && strings.HasSuffix(name, ".pyc")) {
				continue
			}
			return false
		}
		expected, err := files.ReadFile(pluginRoot(previous) + name)
		if err != nil || seen[name] || h.Typeflag != tar.TypeReg || h.Size != int64(len(expected)) {
			return false
		}
		got, err := io.ReadAll(r)
		if err != nil || !bytes.Equal(got, expected) {
			return false
		}
		seen[name] = true
	}
}

//go:embed probe.py
var probe string

func Probe() string { return probe }
