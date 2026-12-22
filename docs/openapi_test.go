package docs

import (
	"testing"

	"go.yaml.in/yaml/v3"
)

type openAPIDoc struct {
	OpenAPI string                    `yaml:"openapi"`
	Paths   map[string]map[string]any `yaml:"paths"`
}

func TestOpenAPISpecDocumentsAllEndpoints(t *testing.T) {
	var doc openAPIDoc
	if err := yaml.Unmarshal(OpenAPISpec, &doc); err != nil {
		t.Fatalf("unmarshal openapi.yaml: %v", err)
	}
	if doc.OpenAPI != "3.1.0" {
		t.Fatalf("openapi version = %q, want 3.1.0", doc.OpenAPI)
	}

	expected := map[string][]string{
		"/healthz":                               {"get"},
		"/auth/register":                         {"post"},
		"/auth/verify-email":                     {"post"},
		"/auth/resend-verification":              {"post"},
		"/auth/login":                            {"post"},
		"/auth/select-tenant":                    {"post"},
		"/auth/refresh":                          {"post"},
		"/auth/logout":                           {"post"},
		"/auth/logout-all":                       {"post"},
		"/auth/forgot-password":                  {"post"},
		"/auth/reset-password":                   {"post"},
		"/auth/change-password":                  {"post"},
		"/branches":                              {"get", "post"},
		"/branches/{branchID}":                   {"get", "put"},
		"/branches/{branchID}/activate":          {"post"},
		"/branches/{branchID}/deactivate":        {"post"},
		"/departments":                           {"get", "post"},
		"/departments/{departmentID}":            {"get", "put"},
		"/departments/{departmentID}/activate":   {"post"},
		"/departments/{departmentID}/deactivate": {"post"},
		"/me":                                    {"get", "patch"},
		"/me/sessions":                           {"get"},
		"/me/sessions/{sessionID}":               {"delete"},
		"/platform/auth/login":                   {"post"},
		"/platform/auth/refresh":                 {"post"},
		"/platform/auth/logout":                  {"post"},
		"/platform/auth/me":                      {"get"},
		"/platform/auth/logout-all":              {"post"},
	}

	for path, methods := range expected {
		ops, ok := doc.Paths[path]
		if !ok {
			t.Errorf("missing path %q in openapi.yaml", path)
			continue
		}
		for _, method := range methods {
			if _, ok := ops[method]; !ok {
				t.Errorf("missing %s operation for %q in openapi.yaml", method, path)
			}
		}
	}
}
