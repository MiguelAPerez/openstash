package server

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/MiguelAPerez/openstash/api"
)

func TestOpenAPIJSON(t *testing.T) {
	srv, _ := testServer(t)
	rec := serve(srv, http.MethodGet, "/openapi.json")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content type = %q", ct)
	}
	var doc struct {
		OpenAPI string                    `json:"openapi"`
		Info    struct{ Title string }    `json:"info"`
		Paths   map[string]map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("not JSON: %v", err)
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.") || doc.Info.Title == "" {
		t.Fatalf("unexpected document: openapi=%q title=%q", doc.OpenAPI, doc.Info.Title)
	}
	if _, ok := doc.Paths["/openapi.json"]["get"]; !ok {
		t.Fatal("the served spec does not describe /openapi.json")
	}
	// Status codes are YAML strings ("200"), so they must stay JSON object keys.
	if !strings.Contains(rec.Body.String(), `"200":`) {
		t.Fatal(`response codes lost their "200" keys`)
	}
}

func TestOpenAPIYAML(t *testing.T) {
	srv, _ := testServer(t)
	rec := serve(srv, http.MethodGet, "/openapi.yaml")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/yaml") {
		t.Fatalf("content type = %q", ct)
	}
	if rec.Body.String() != string(api.ServeSpecYAML) {
		t.Fatal("YAML body differs from api/serve.openapi.yaml")
	}
}

// The spec is part of the API, so it stays reachable when the UI is off.
func TestOpenAPIWithUIDisabled(t *testing.T) {
	_, st := testServer(t)
	srv := NewWithOptions(st, ":0", 0, Options{DisableUI: true})
	for _, url := range []string{"/openapi.json", "/openapi.yaml"} {
		if rec := serve(srv, http.MethodGet, url); rec.Code != http.StatusOK {
			t.Errorf("GET %s with UI disabled = %d, want 200", url, rec.Code)
		}
	}
}

// Every route is documented in api/serve.openapi.yaml and every documented
// operation is routed, so the served contract can't drift from the server.
func TestRoutesMatchContract(t *testing.T) {
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(api.ServeSpecYAML, &doc); err != nil {
		t.Fatal(err)
	}
	methods := []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}
	var documented []string
	for path, item := range doc.Paths {
		for m := range item {
			if slices.Contains(methods, m) {
				documented = append(documented, strings.ToUpper(m)+" "+path)
			}
		}
	}
	srv, _ := testServer(t)
	var routed []string
	for _, rt := range srv.routes() {
		routed = append(routed, rt.pattern)
	}
	slices.Sort(documented)
	slices.Sort(routed)
	for _, r := range routed {
		if !slices.Contains(documented, r) {
			t.Errorf("route %q is missing from api/serve.openapi.yaml", r)
		}
	}
	for _, d := range documented {
		if !slices.Contains(routed, d) {
			t.Errorf("api/serve.openapi.yaml documents %q, but the server has no such route", d)
		}
	}
}
