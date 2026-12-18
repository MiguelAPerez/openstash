// Package api embeds the OpenAPI contract of `openstash serve`, so the binary
// can serve its own spec (GET /openapi.json and /openapi.yaml).
package api

import _ "embed"

// ServeSpecYAML is serve.openapi.yaml, the contract of the serve HTTP API.
//
//go:embed serve.openapi.yaml
var ServeSpecYAML []byte
