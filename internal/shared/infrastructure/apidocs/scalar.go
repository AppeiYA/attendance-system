// Package apidocs serves the OpenAPI specification and the Scalar API reference UI.
package apidocs

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	defaultTitle    = "Attendance System API Reference"
	defaultDocsPath = "/docs"
	defaultSpecPath = "/openapi.yaml"
)

var scalarTemplate = template.Must(template.New("scalar").Parse(`<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>{{.Title}}</title>
  </head>
  <body>
    <script id="api-reference" data-url="{{.SpecURL}}"></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>
`))

// ScalarOptions customizes the routes and metadata used by Register.
type ScalarOptions struct {
	Title    string
	DocsPath string
	SpecPath string
	SpecURL  string
}

// Register mounts the Scalar UI and OpenAPI specification endpoints on router.
func Register(router gin.IRoutes, spec []byte, options ...ScalarOptions) error {
	if router == nil {
		return fmt.Errorf("apidocs: router is required")
	}
	if len(spec) == 0 {
		return fmt.Errorf("apidocs: OpenAPI spec is required")
	}

	var opts ScalarOptions
	if len(options) > 0 {
		opts = options[0]
	}
	if opts.Title == "" {
		opts.Title = defaultTitle
	}
	if opts.DocsPath == "" {
		opts.DocsPath = defaultDocsPath
	}
	if opts.SpecPath == "" {
		opts.SpecPath = defaultSpecPath
	}
	if opts.SpecURL == "" {
		opts.SpecURL = opts.SpecPath
	}

	var page bytes.Buffer
	if err := scalarTemplate.Execute(&page, struct {
		Title   string
		SpecURL string
	}{
		Title:   opts.Title,
		SpecURL: opts.SpecURL,
	}); err != nil {
		return fmt.Errorf("apidocs: render Scalar page: %w", err)
	}

	htmlBytes := page.Bytes()
	specBytes := bytes.Clone(spec)

	router.GET(opts.DocsPath, func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", htmlBytes)
	})
	router.GET(opts.SpecPath, func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml; charset=utf-8", specBytes)
	})

	return nil
}
