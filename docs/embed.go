package docs

import _ "embed"

// OpenAPISpec contains the embedded OpenAPI 3.1 specification for the HTTP API.
//
//go:embed openapi.yaml
var OpenAPISpec []byte
