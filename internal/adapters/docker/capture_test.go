package docker

import (
	"bytes"
	"testing"
)

func TestCaptureLimit(t *testing.T) {
	var b captureBuffer
	if _, e := b.Write(bytes.Repeat([]byte{1}, 1<<20)); e != nil {
		t.Fatal(e)
	}
	if _, e := b.Write([]byte{0}); e == nil {
		t.Fatal("unbounded")
	}
}
