package api

import (
	"net/http"
	"strings"
)

// CORS lets a browser call this API from another origin. Every request the frontend sends
// carries Content-Type: application/json (and sometimes Authorization), so browsers treat it
// as non-simple and send an OPTIONS preflight first; without this, that preflight has no route
// and the stdlib mux answers it with a bare 405, which the browser reports as a network error
// before the real request is ever sent.
//
// allowedOrigins is CORS_ALLOWED_ORIGINS: a comma-separated allowlist, or "*" (the default) to
// allow any origin. A wildcard is safe here because the API is read by a bearer token rather
// than cookies, so there is no ambient credential for a third-party origin to ride on.
func CORS(allowedOrigins string, next http.Handler) http.Handler {
	wildcard := strings.TrimSpace(allowedOrigins) == "*"

	allowed := make(map[string]struct{})
	if !wildcard {
		for _, origin := range strings.Split(allowedOrigins, ",") {
			if origin = strings.TrimSpace(origin); origin != "" {
				allowed[origin] = struct{}{}
			}
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if wildcard {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else if _, ok := allowed[origin]; ok {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
			}

			if w.Header().Get("Access-Control-Allow-Origin") != "" {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept")
				w.Header().Set("Access-Control-Max-Age", "600")
			}
		}

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
