package server

import (
	"net/http"
	"time"

	"github.com/MiguelAPerez/openstash/internal/store"
)

// DefaultMaxBodyBytes caps the POST /v1/specs request body when no override is
// configured. The body only carries a handful of short string fields, so the
// default is deliberately small; raise it via OPENSTASH_MAX_BODY_BYTES if you
// post specs by value through a field rather than a URL/path.
const DefaultMaxBodyBytes int64 = 64 << 10 // 64 KiB

// Server exposes the openstash store over HTTP.
type Server struct {
	store        *store.Store
	http         *http.Server
	maxBodyBytes int64
	self         *selfSpec
}

// Options configures optional server features.
type Options struct {
	// DisableUI turns off the browser UI served at "/".
	DisableUI bool
	// AllowedHosts adds Host header names the server answers to, besides
	// localhost, *.localhost, IP literals and the bind host; "*" allows any.
	// See hostPolicy for how wildcard binds are treated.
	AllowedHosts []string
}

// New builds an HTTP server listening on addr. A maxBodyBytes <= 0 falls back to
// DefaultMaxBodyBytes.
func New(st *store.Store, addr string, maxBodyBytes int64) *Server {
	return NewWithOptions(st, addr, maxBodyBytes, Options{})
}

// NewWithOptions is New with optional features configured.
func NewWithOptions(st *store.Store, addr string, maxBodyBytes int64, opts Options) *Server {
	if maxBodyBytes <= 0 {
		maxBodyBytes = DefaultMaxBodyBytes
	}
	s := &Server{store: st, maxBodyBytes: maxBodyBytes, self: mustLoadSelfSpec()}
	mux := http.NewServeMux()
	for _, rt := range s.routes() {
		mux.HandleFunc(rt.pattern, rt.handler)
	}
	if !opts.DisableUI {
		s.registerUI(mux)
	}
	s.http = &http.Server{
		Addr:              addr,
		Handler:           newHostPolicy(addr, opts.AllowedHosts).wrap(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	return s
}

type route struct {
	pattern string // "METHOD /path", Go 1.22 ServeMux syntax
	handler http.HandlerFunc
}

// routes lists the API, one entry per operation in api/serve.openapi.yaml
// (TestRoutesMatchContract keeps the two in step). The UI is registered apart.
func (s *Server) routes() []route {
	return []route{
		{"GET /health", s.handleHealth},
		{"GET /openapi.json", s.handleOpenAPIJSON},
		{"GET /openapi.yaml", s.handleOpenAPIYAML},
		{"GET /v1/specs", s.handleListSpecs},
		{"POST /v1/specs", s.handleAddSpec},
		{"GET /v1/specs/{specKey}", s.handleDumpLatest},
		{"POST /v1/specs/{specKey}/pull", s.handlePull},
		{"GET /v1/specs/{specKey}/versions", s.handleListVersions},
		{"GET /v1/specs/{specKey}/versions/{version}", s.handleDumpVersion},
		{"GET /v1/specs/{specKey}/versions/{version}/operations", s.handleOperations},
		{"GET /v1/specs/{specKey}/versions/{version}/schemas/{name}", s.handleSchema},
		{"GET /v1/specs/{specKey}/timeline", s.handleTimeline},
		{"GET /v1/specs/{specKey}/compare", s.handleCompare},
		{"GET /v1/specs/{specKey}/compare/definition", s.handleCompareDefinition},
	}
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error {
	return s.http.ListenAndServe()
}

// Handler returns the root handler (for tests).
func (s *Server) Handler() http.Handler {
	return s.http.Handler
}
