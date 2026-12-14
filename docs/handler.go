package docs

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"net/http"

	"go-balance-tracker-be/internal/api"
)

const contentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self' https://cdn.jsdelivr.net; " +
	"style-src 'self' https://cdn.jsdelivr.net 'unsafe-inline'; " +
	"img-src 'self' data: https://cdn.jsdelivr.net; " +
	"font-src 'self' data:; " +
	"connect-src 'self' https://cdn.jsdelivr.net; " +
	"frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

var (
	//go:embed index.html
	indexHTML []byte
	//go:embed app.css
	appCSS []byte
	//go:embed app.js
	appJavaScript []byte
	//go:embed openapi.yaml
	openAPISpec []byte

	openAPISpecETag = func() string {
		sum := sha256.Sum256(openAPISpec)
		return `"` + hex.EncodeToString(sum[:]) + `"`
	}()
)

// RegisterRoutes serves the Scalar API Reference and its OpenAPI document from
// the application's existing HTTP server, so no separate docs process is needed.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /docs", serveIndex)
	mux.HandleFunc("GET /docs/", serveIndex)
	mux.HandleFunc("GET /docs/app.css", serveCSS)
	mux.HandleFunc("GET /docs/app.js", serveJavaScript)
	mux.HandleFunc("GET /docs/openapi.yaml", serveOpenAPI)

	mux.HandleFunc("/docs", methodNotAllowed)
	mux.HandleFunc("/docs/", methodNotAllowed)
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/docs" && r.URL.Path != "/docs/" {
		notFound(w)
		return
	}
	setDocumentHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(indexHTML)
}

func serveCSS(w http.ResponseWriter, _ *http.Request) {
	setDocumentHeaders(w)
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(appCSS)
}

func serveJavaScript(w http.ResponseWriter, _ *http.Request) {
	setDocumentHeaders(w)
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(appJavaScript)
}

func serveOpenAPI(w http.ResponseWriter, r *http.Request) {
	setDocumentHeaders(w)
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", openAPISpecETag)

	if r.Header.Get("If-None-Match") == openAPISpecETag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(openAPISpec)
}

func setDocumentHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

func methodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Allow", "GET")
	api.WriteProblem(
		w,
		http.StatusMethodNotAllowed,
		"method_not_allowed",
		"Method Not Allowed",
		"API documentation only supports GET requests.",
	)
}

func notFound(w http.ResponseWriter) {
	api.WriteProblem(
		w,
		http.StatusNotFound,
		"not_found",
		"Not Found",
		"The requested documentation resource does not exist.",
	)
}
