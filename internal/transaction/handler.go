package transaction

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"go-balance-tracker-be/internal/api"
)

// Handler exposes transaction use cases over HTTP.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

// RegisterRoutes registers the CRUD resource and JSON method-not-found handlers.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/transactions", h.list)
	mux.HandleFunc("POST /v1/transactions", h.create)
	mux.HandleFunc("GET /v1/transactions/{id}", h.get)
	mux.HandleFunc("PUT /v1/transactions/{id}", h.update)
	mux.HandleFunc("DELETE /v1/transactions/{id}", h.delete)

	mux.HandleFunc("/v1/transactions", methodNotAllowed("GET, POST"))
	mux.HandleFunc("/v1/transactions/{id}", methodNotAllowed("GET, PUT, DELETE"))
}

type createRequest struct {
	UserID      string     `json:"user_id"`
	Type        Type       `json:"type"`
	Amount      string     `json:"amount"`
	Category    string     `json:"category"`
	Description *string    `json:"description"`
	Date        *time.Time `json:"date"`
}

type updateRequest struct {
	Type        Type       `json:"type"`
	Amount      string     `json:"amount"`
	Category    string     `json:"category"`
	Description *string    `json:"description"`
	Date        *time.Time `json:"date"`
}

type listResponse struct {
	Items      []Transaction `json:"items"`
	NextCursor string        `json:"next_cursor,omitempty"`
	HasMore    bool          `json:"has_more"`
}

type cursorPayload struct {
	Date time.Time `json:"date"`
	ID   string    `json:"id"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	if !api.RequireJSON(w, r) {
		return
	}

	var request createRequest
	if !api.DecodeJSON(w, r, &request) {
		return
	}

	created, err := h.service.Create(r.Context(), CreateInput{
		UserID:      request.UserID,
		Type:        request.Type,
		Amount:      request.Amount,
		Category:    request.Category,
		Description: request.Description,
		Date:        request.Date,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Location", "/v1/transactions/"+url.PathEscape(created.ID))
	api.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	transaction, err := h.service.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	api.WriteJSON(w, http.StatusOK, transaction)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	params, err := parseListParams(r.URL.Query())
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	result, err := h.service.List(r.Context(), params)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	response := listResponse{Items: result.Items, HasMore: result.HasMore}
	if result.NextCursor != nil {
		response.NextCursor = encodeCursor(*result.NextCursor)
	}
	api.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	if !api.RequireJSON(w, r) {
		return
	}

	var request updateRequest
	if !api.DecodeJSON(w, r, &request) {
		return
	}

	updated, err := h.service.Update(r.Context(), r.PathValue("id"), UpdateInput{
		Type:        request.Type,
		Amount:      request.Amount,
		Category:    request.Category,
		Description: request.Description,
		Date:        request.Date,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	api.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Delete(r.Context(), r.PathValue("id")); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var validationError *ValidationError
	if errors.As(err, &validationError) {
		violations := make([]api.Violation, 0, len(validationError.Fields))
		for _, field := range validationError.Fields {
			violations = append(violations, api.Violation{Field: field.Field, Reason: field.Reason})
		}
		api.WriteProblemWithViolations(
			w,
			http.StatusUnprocessableEntity,
			"validation_error",
			"Validation Failed",
			"One or more fields are invalid.",
			violations,
		)
		return
	}

	if errors.Is(err, ErrNotFound) {
		api.WriteProblem(w, http.StatusNotFound, "not_found", "Not Found", "Transaction not found.")
		return
	}

	h.logger.Error("transaction request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	api.WriteProblem(
		w,
		http.StatusInternalServerError,
		"internal_error",
		"Internal Server Error",
		"An unexpected error occurred.",
	)
}

func parseListParams(query url.Values) (ListParams, error) {
	params := ListParams{Limit: DefaultListLimit}
	violations := make([]FieldError, 0)

	keys := make([]string, 0, len(query))
	for key := range query {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		switch key {
		case "user_id", "type", "limit", "cursor":
		default:
			violations = append(violations, FieldError{Field: key, Reason: "is not a supported query parameter"})
		}
	}

	params.UserID = query.Get("user_id")
	if query.Has("limit") {
		limit, err := strconv.Atoi(query.Get("limit"))
		if err != nil {
			violations = append(violations, FieldError{Field: "limit", Reason: "must be an integer between 1 and 100"})
		} else {
			params.Limit = limit
		}
	}
	if query.Has("type") {
		transactionType := Type(query.Get("type"))
		if !transactionType.Valid() {
			violations = append(violations, FieldError{Field: "type", Reason: "must be INCOME or EXPENSE"})
		} else {
			params.Type = &transactionType
		}
	}
	if query.Has("cursor") {
		cursor, err := decodeCursor(query.Get("cursor"))
		if err != nil {
			violations = append(violations, FieldError{Field: "cursor", Reason: "must be a valid next_cursor value"})
		} else {
			params.Cursor = &cursor
		}
	}

	if len(violations) > 0 {
		return ListParams{}, &ValidationError{Fields: violations}
	}
	return params, nil
}

func encodeCursor(cursor Cursor) string {
	payload, _ := json.Marshal(cursorPayload{Date: cursor.Date.UTC(), ID: cursor.ID})
	return base64.RawURLEncoding.EncodeToString(payload)
}

func decodeCursor(value string) (Cursor, error) {
	if value == "" || len(value) > 4096 {
		return Cursor{}, errors.New("invalid cursor length")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return Cursor{}, err
	}

	var payload cursorPayload
	if err := json.Unmarshal(decoded, &payload); err != nil {
		return Cursor{}, err
	}
	if payload.ID == "" || payload.Date.IsZero() {
		return Cursor{}, errors.New("incomplete cursor")
	}
	return Cursor{Date: payload.Date.UTC(), ID: strings.TrimSpace(payload.ID)}, nil
}

func methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", allow)
		api.WriteProblem(
			w,
			http.StatusMethodNotAllowed,
			"method_not_allowed",
			"Method Not Allowed",
			"The requested method is not supported for this resource.",
		)
	}
}
