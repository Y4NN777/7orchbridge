// Package assets bundles only the approved native discovery extension.
package assets

import (
	"archive/tar"
	"bytes"
	"embed"
)

//go:embed native/agentzero/plugin.yaml native/agentzero/api/handshake.py schemas/discovery-v1.json
var files embed.FS

// Bundle builds a deterministic archive relative to the dedicated user volume.
func Bundle() ([]byte, error) {
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	for _, name := range []string{"plugin.yaml", "api/handshake.py"} {
		data, err := files.ReadFile("native/agentzero/" + name)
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
