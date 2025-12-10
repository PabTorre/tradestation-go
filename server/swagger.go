package main

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed swagger-ui
var swaggerUIFiles embed.FS

//go:embed openapi.yaml
var openAPISpec embed.FS

// setupSwagger sets up Swagger UI at /api/
func setupSwagger(mux *http.ServeMux) {
	// Serve OpenAPI spec
	mux.HandleFunc("/api/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		spec, err := openAPISpec.ReadFile("openapi.yaml")
		if err != nil {
			http.Error(w, "Failed to read OpenAPI spec", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/yaml")
		w.Write(spec)
	})

	// Serve Swagger UI with nav bar wrapper
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		// If requesting index.html, wrap it with nav bar
		if r.URL.Path == "/api/" || r.URL.Path == "/api/index.html" {
			swaggerFS, err := fs.Sub(swaggerUIFiles, "swagger-ui/dist")
			if err != nil {
				http.Error(w, "Failed to load Swagger UI", http.StatusInternalServerError)
				return
			}
			
			indexHTML, err := swaggerFS.Open("index.html")
			if err != nil {
				http.Error(w, "Failed to load index.html", http.StatusInternalServerError)
				return
			}
			defer indexHTML.Close()
			
			// Read the original HTML
			var htmlContent strings.Builder
			io.Copy(&htmlContent, indexHTML)
			
			// Inject nav bar before the body content
			nav := renderNav("/api/")
			html := htmlContent.String()
			// Insert nav after <body> tag
			html = strings.Replace(html, "<body>", "<body>\n"+nav, 1)
			
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(html))
			return
		}
		
		// Serve other Swagger UI files normally
		swaggerFS, err := fs.Sub(swaggerUIFiles, "swagger-ui/dist")
		if err != nil {
			http.Error(w, "Failed to create sub FS", http.StatusInternalServerError)
			return
		}
		
		http.StripPrefix("/api/", http.FileServer(http.FS(swaggerFS))).ServeHTTP(w, r)
	})

	// Redirect /api to /api/
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api/", http.StatusMovedPermanently)
	})
}
