package assets

import (
	"archive/tar"
	"bytes"
	"io"
	"testing"
)

func TestBundle(t *testing.T) {
	b, err := Bundle()
	if err != nil {
		t.Fatal(err)
	}
	r := tar.NewReader(bytes.NewReader(b))
	for _, name := range []string{"plugins/orchbridge/plugin.yaml", "plugins/orchbridge/api/handshake.py"} {
		h, e := r.Next()
		if e != nil || h.Name != name || h.Typeflag != tar.TypeReg || h.Size == 0 {
			t.Fatal(h, e)
		}
	}
	if _, e := r.Next(); e != io.EOF {
		t.Fatal("extra entries")
	}
}
