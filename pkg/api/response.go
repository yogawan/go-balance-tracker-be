package api

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

type ProblemDetails struct {
	Type     string      `json:"type"`
	Title    string      `json:"title"`
	Detail   string      `json:"detail"`
	Status   int         `json:"status"`
	Instance string      `json:"instance,omitempty"`
	Fields   interface{} `json:"fields,omitempty"`
}

func WriteProblem(w http.ResponseWriter, status int, problemType, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ProblemDetails{
		Type:   problemType,
		Title:  title,
		Detail: detail,
		Status: status,
	})
}

func WriteProblemWithFields(w http.ResponseWriter, status int, problemType, title, detail string, fields interface{}) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ProblemDetails{
		Type:   problemType,
		Title:  title,
		Detail: detail,
		Status: status,
		Fields: fields,
	})
}

type Violation struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

func WriteProblemWithViolations(w http.ResponseWriter, status int, problemType, title, detail string, violations []Violation) {
	WriteProblemWithFields(w, status, problemType, title, detail, violations)
}

func DecodeJSON(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	if r.Header.Get("Content-Type") != "application/json" {
		WriteProblem(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Unsupported Media Type", "Request body must be application/json.")
		return false
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		if err == io.EOF {
			WriteProblem(w, http.StatusBadRequest, "bad_request", "Bad Request", "Request body cannot be empty.")
		} else {
			WriteProblem(w, http.StatusBadRequest, "bad_request", "Bad Request", "Invalid JSON in request body.")
		}
		return false
	}
	return true
}

func RequireJSON(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("Content-Type") != "application/json" {
		WriteProblem(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Unsupported Media Type", "Request body must be application/json.")
		return false
	}
	return true
}

func AcceptsJSON(header string) bool {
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
