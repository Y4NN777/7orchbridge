package docker

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Y4NN777/7orchbridge/assets"
)

func TestPackagePairing(t *testing.T) {
	raw, err := os.ReadFile("../../../assets/configs/release.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Platform, Image, Runtime, Extension, Network string
		Protocol                                     int
		Operations                                   []string
	}
	if json.Unmarshal(raw, &m) != nil || m.Image != QualifiedImage || m.Platform != "linux/amd64" || m.Network != "none" || m.Protocol != 1 || m.Extension != "0.3.0" || m.Operations == nil || len(m.Operations) != 1 || m.Operations[0] != "browser.capture" || len(m.Runtime) != 40 || !strings.Contains(assets.Probe(), m.Runtime) {
		t.Fatal("release and runtime mismatch")
	}
}
