package docs

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestMux() *http.ServeMux {
	mux := http.NewServeMux()
	RegisterRoutes(mux)
	return mux
}

func TestDocumentationRoutes(t *testing.T) {
	mux := newTestMux()

	tests := []struct {
		name         string
		method       string
		path         string
		headers      map[string]string
		wantStatus   int
		wantType     string
		wantContains string
	}{
		{
			name:         "index",
			method:       http.MethodGet,
			path:         "/docs",
			headers:      map[string]string{"Accept": "text/html"},
			wantStatus:   http.StatusOK,
			wantType:     "text/html; charset=utf-8",
			wantContains: "/docs/app.js",
		},
		{
			name:         "index trailing slash",
			method:       http.MethodGet,
			path:         "/docs/",
			wantStatus:   http.StatusOK,
			wantType:     "text/html; charset=utf-8",
			wantContains: "Go Balance Tracker API Reference",
		},
		{
			name:         "javascript",
			method:       http.MethodGet,
			path:         "/docs/app.js",
			wantStatus:   http.StatusOK,
			wantType:     "text/javascript; charset=utf-8",
			wantContains: "@scalar/api-reference@1.88.0",
		},
		{
			name:         "stylesheet",
			method:       http.MethodGet,
			path:         "/docs/app.css",
			wantStatus:   http.StatusOK,
			wantType:     "text/css; charset=utf-8",
			wantContains: "background",
		},
		{
			name:         "openapi",
			method:       http.MethodGet,
			path:         "/docs/openapi.yaml",
			wantStatus:   http.StatusOK,
			wantType:     "application/yaml; charset=utf-8",
			wantContains: "openapi: 3.1.0",
		},
		{
			name:       "unknown docs asset",
			method:     http.MethodGet,
			path:       "/docs/unknown",
			wantStatus: http.StatusNotFound,
			wantType:   "application/problem+json; charset=utf-8",
		},
		{
			name:       "wrong method",
			method:     http.MethodPost,
			path:       "/docs",
			wantStatus: http.StatusMethodNotAllowed,
			wantType:   "application/problem+json; charset=utf-8",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			for key, value := range test.headers {
				request.Header.Set(key, value)
			}
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if contentType := recorder.Header().Get("Content-Type"); contentType != test.wantType {
				t.Errorf("Content-Type = %q, want %q", contentType, test.wantType)
			}
			if test.wantContains != "" && !strings.Contains(recorder.Body.String(), test.wantContains) {
				t.Errorf("body does not contain %q", test.wantContains)
			}
			if test.wantStatus == http.StatusOK {
				if policy := recorder.Header().Get("Content-Security-Policy"); policy == "" {
					t.Error("Content-Security-Policy is missing")
				}
			}
			if test.wantStatus == http.StatusMethodNotAllowed && recorder.Header().Get("Allow") != "GET" {
				t.Errorf("Allow = %q", recorder.Header().Get("Allow"))
			}
		})
	}
}

func TestOpenAPISCaching(t *testing.T) {
	mux := newTestMux()
	first := httptest.NewRecorder()
	mux.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/docs/openapi.yaml", nil))

	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d", first.Code)
	}
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("ETag is missing")
	}

	request := httptest.NewRequest(http.MethodGet, "/docs/openapi.yaml", nil)
	request.Header.Set("If-None-Match", etag)
	second := httptest.NewRecorder()
	mux.ServeHTTP(second, request)

	if second.Code != http.StatusNotModified {
		t.Fatalf("second status = %d, want %d", second.Code, http.StatusNotModified)
	}
	if second.Body.Len() != 0 {
		t.Errorf("304 body = %q", second.Body.String())
	}
}
