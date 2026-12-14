package api

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

// Violation describes one invalid request field.
type Violation struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// Problem is an RFC 9457 problem details response.
type Problem struct {
	Type   string      `json:"type"`
	Title  string      `json:"title"`
	Status int         `json:"status"`
	Detail string      `json:"detail"`
	Code   string      `json:"code"`
	Errors []Violation `json:"errors,omitempty"`
}

// WriteJSON writes a JSON response without escaping HTML characters.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)

	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
}

// WriteProblem writes a consistent error response.
func WriteProblem(w http.ResponseWriter, status int, code, title, detail string) {
	WriteProblemWithViolations(w, status, code, title, detail, nil)
}

// WriteProblemWithViolations writes an error response with field-level details.
func WriteProblemWithViolations(w http.ResponseWriter, status int, code, title, detail string, violations []Violation) {
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)

	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(Problem{
		Type:   "about:blank",
		Title:  title,
		Status: status,
		Detail: detail,
		Code:   code,
		Errors: violations,
	})
}

// RequireJSON rejects write requests that do not use application/json.
func RequireJSON(w http.ResponseWriter, r *http.Request) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		WriteProblem(
			w,
			http.StatusUnsupportedMediaType,
			"unsupported_media_type",
			"Unsupported Media Type",
			"Content-Type must be application/json.",
		)
		return false
	}
	return true
}

// DecodeJSON decodes exactly one JSON value and rejects unknown fields,
// oversized bodies, malformed JSON, and trailing data.
func DecodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		var maxBytesError *http.MaxBytesError
		switch {
		case errors.As(err, &maxBytesError):
			WriteProblem(
				w,
				http.StatusRequestEntityTooLarge,
				"payload_too_large",
				"Payload Too Large",
				"Request body must not exceed 1 MiB.",
			)
		case errors.Is(err, io.EOF):
			WriteProblem(w, http.StatusBadRequest, "malformed_request", "Bad Request", "Request body is required.")
		default:
			WriteProblem(
				w,
				http.StatusBadRequest,
				"malformed_request",
				"Bad Request",
				"Request body must be valid JSON with the documented fields and types.",
			)
		}
		return false
	}

	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		WriteProblem(
			w,
			http.StatusBadRequest,
			"malformed_request",
			"Bad Request",
			"Request body must contain exactly one JSON value.",
		)
		return false
	}

	return true
}
