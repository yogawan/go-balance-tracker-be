package api

import (
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

// AcceptJSON returns 406 when the client cannot accept a JSON response.
func AcceptJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !acceptsJSON(r.Header.Get("Accept")) {
			WriteProblem(
				w,
				http.StatusNotAcceptable,
				"not_acceptable",
				"Not Acceptable",
				"This API only provides JSON responses.",
			)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func acceptsJSON(header string) bool {
	if strings.TrimSpace(header) == "" {
		return true
	}

	for _, value := range strings.Split(header, ",") {
		mediaType, parameters, err := mime.ParseMediaType(strings.TrimSpace(value))
		if err != nil {
			continue
		}
		if quality, ok := parameters["q"]; ok {
			parsed, err := strconv.ParseFloat(quality, 64)
			if err != nil || parsed == 0 {
				continue
			}
		}

		switch mediaType {
		case "*/*", "application/*", "application/json", "application/problem+json":
			return true
		}
	}
	return false
}

// Recover converts a panic into a generic 500 response and logs no internals to clients.
func Recover(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error("panic while handling request", "method", r.Method, "path", r.URL.Path, "panic", recovered)
				WriteProblem(
					w,
					http.StatusInternalServerError,
					"internal_error",
					"Internal Server Error",
					"An unexpected error occurred.",
				)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
