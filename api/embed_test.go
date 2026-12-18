package api

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The contract's info.version tracks the release (commitizen bumps both), so a
// stored copy of it grows a timeline across upgrades.
func TestServeSpecVersionMatchesRelease(t *testing.T) {
	raw, err := os.ReadFile("../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Info struct {
			Version string `yaml:"version"`
		} `yaml:"info"`
	}
	if err := yaml.Unmarshal(ServeSpecYAML, &doc); err != nil {
		t.Fatal(err)
	}
	if want := strings.TrimSpace(string(raw)); doc.Info.Version != want {
		t.Fatalf("serve.openapi.yaml info.version = %q, VERSION = %q", doc.Info.Version, want)
	}
}
