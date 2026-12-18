package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"gopkg.in/yaml.v3"

	"github.com/MiguelAPerez/openstash/api"
)

// selfSpec is the server's own contract (api/serve.openapi.yaml), served as
// YAML as-is and as JSON converted once at startup.
type selfSpec struct {
	yaml []byte
	json []byte
}

func loadSelfSpec(src []byte) (*selfSpec, error) {
	var doc map[string]any
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, fmt.Errorf("parse serve.openapi.yaml: %w", err)
	}
	js, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("convert serve.openapi.yaml to JSON: %w", err)
	}
	return &selfSpec{yaml: src, json: js}, nil
}

func mustLoadSelfSpec() *selfSpec {
	s, err := loadSelfSpec(api.ServeSpecYAML)
	if err != nil {
		panic(err) // embedded at compile time and covered by tests
	}
	return s
}

func (s *Server) handleOpenAPIJSON(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(s.self.json)
}

func (s *Server) handleOpenAPIYAML(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(s.self.yaml)
}
