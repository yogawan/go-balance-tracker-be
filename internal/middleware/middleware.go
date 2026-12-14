package middleware

import (
	"log/slog"
	"net/http"

	"go-balance-tracker-be/pkg/api"
)

func JSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !acceptsJSON(r.Header.Get("Accept")) {
			api.WriteProblem(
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

func RecoverPanic(logger *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					logger.Error("panic while handling request",
						"method", r.Method,
						"path", r.URL.Path,
						"panic", recovered,
					)
					api.WriteProblem(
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
}

func acceptsJSON(header string) bool {
	return api.AcceptsJSON(header)
}
