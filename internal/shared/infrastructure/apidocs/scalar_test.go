package apidocs

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRegisterRequiresRouterAndSpec(t *testing.T) {
	gin.SetMode(gin.TestMode)

	if err := Register(nil, []byte("openapi: 3.1.0")); err == nil {
		t.Fatal("Register(nil, spec) succeeded, want error")
	}

	router := gin.New()
	if err := Register(router, nil); err == nil {
		t.Fatal("Register(router, nil) succeeded, want error")
	}
}

func TestRegisterServesScalarAndOpenAPISpec(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	spec := []byte("openapi: 3.1.0\ninfo:\n  title: Test API\n  version: 1.0.0\n")
	if err := Register(router, spec); err != nil {
		t.Fatalf("Register: %v", err)
	}

	docsReq := httptest.NewRequest(http.MethodGet, "/docs", nil)
	docsResp := httptest.NewRecorder()
	router.ServeHTTP(docsResp, docsReq)

	if docsResp.Code != http.StatusOK {
		t.Fatalf("GET /docs status = %d, want %d", docsResp.Code, http.StatusOK)
	}
	if ct := docsResp.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("GET /docs Content-Type = %q, want text/html", ct)
	}
	body := docsResp.Body.String()
	if !strings.Contains(body, "@scalar/api-reference") {
		t.Fatalf("GET /docs missing Scalar script: %s", body)
	}
	if !strings.Contains(body, `data-url="/openapi.yaml"`) {
		t.Fatalf("GET /docs missing spec URL: %s", body)
	}

	specReq := httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil)
	specResp := httptest.NewRecorder()
	router.ServeHTTP(specResp, specReq)

	if specResp.Code != http.StatusOK {
		t.Fatalf("GET /openapi.yaml status = %d, want %d", specResp.Code, http.StatusOK)
	}
	if ct := specResp.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/yaml") {
		t.Fatalf("GET /openapi.yaml Content-Type = %q, want application/yaml", ct)
	}
	if specResp.Body.String() != string(spec) {
		t.Fatalf("GET /openapi.yaml body = %q, want %q", specResp.Body.String(), string(spec))
	}
}

func TestRegisterSupportsCustomOptionsAndEscapesHTML(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	spec := []byte("openapi: 3.1.0\n")
	err := Register(router, spec, ScalarOptions{
		Title:    `Custom <Docs>`,
		DocsPath: "/reference",
		SpecPath: "/api-spec.yaml",
		SpecURL:  "/api-spec.yaml",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/reference", nil))
	if resp.Code != http.StatusOK {
		t.Fatalf("GET /reference status = %d, want %d", resp.Code, http.StatusOK)
	}
	body := resp.Body.String()
	if strings.Contains(body, "<Docs>") {
		t.Fatalf("title was not HTML-escaped: %s", body)
	}
	if !strings.Contains(body, "Custom &lt;Docs&gt;") {
		t.Fatalf("missing escaped title in body: %s", body)
	}
	if !strings.Contains(body, `data-url="/api-spec.yaml"`) {
		t.Fatalf("missing custom spec URL in body: %s", body)
	}
}
