package handler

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

	"github.com/go-chi/chi/v5"
	"go-balance-tracker-be/internal/domain"
	"go-balance-tracker-be/internal/service"
	"go-balance-tracker-be/pkg/api"
)

type TransactionHandler struct {
	service *service.TransactionService
	logger  *slog.Logger
}

func NewTransactionHandler(svc *service.TransactionService, logger *slog.Logger) *TransactionHandler {
	return &TransactionHandler{service: svc, logger: logger}
}

func (h *TransactionHandler) Register(r chi.Router) {
	r.Post("/transactions", h.create)
	r.Get("/transactions", h.list)
	r.Get("/transactions/{id}", h.get)
	r.Put("/transactions/{id}", h.update)
	r.Delete("/transactions/{id}", h.delete)
}

type createRequest struct {
	UserID      string     `json:"user_id"`
	Type        string     `json:"type"`
	Amount      string     `json:"amount"`
	Category    string     `json:"category"`
	Description *string    `json:"description"`
	Date        *time.Time `json:"date"`
}

type updateRequest struct {
	Type        string     `json:"type"`
	Amount      string     `json:"amount"`
	Category    string     `json:"category"`
	Description *string    `json:"description"`
	Date        *time.Time `json:"date"`
}

type transactionResponse struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	Type        string     `json:"type"`
	Amount      string     `json:"amount"`
	Category    string     `json:"category"`
	Description *string    `json:"description"`
	Date        time.Time  `json:"date"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type listResponse struct {
	Items      []transactionResponse `json:"items"`
	NextCursor string                `json:"next_cursor,omitempty"`
	HasMore    bool                  `json:"has_more"`
}

type cursorPayload struct {
	Date time.Time `json:"date"`
	ID   string    `json:"id"`
}

func (h *TransactionHandler) create(w http.ResponseWriter, r *http.Request) {
	if !api.RequireJSON(w, r) {
		return
	}

	var req createRequest
	if !api.DecodeJSON(w, r, &req) {
		return
	}

	created, err := h.service.Create(r.Context(), domain.CreateInput{
		UserID:      req.UserID,
		Type:        domain.Type(req.Type),
		Amount:      req.Amount,
		Category:    req.Category,
		Description: req.Description,
		Date:        req.Date,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Location", "/v1/transactions/"+url.PathEscape(created.ID))
	api.WriteJSON(w, http.StatusCreated, fromDomain(created))
}

func (h *TransactionHandler) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	transaction, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	api.WriteJSON(w, http.StatusOK, fromDomain(transaction))
}

func (h *TransactionHandler) list(w http.ResponseWriter, r *http.Request) {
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

	items := make([]transactionResponse, len(result.Items))
	for i, t := range result.Items {
		items[i] = fromDomain(t)
	}

	response := listResponse{Items: items, HasMore: result.HasMore}
	if result.NextCursor != nil {
		response.NextCursor = encodeCursor(*result.NextCursor)
	}
	api.WriteJSON(w, http.StatusOK, response)
}

func (h *TransactionHandler) update(w http.ResponseWriter, r *http.Request) {
	if !api.RequireJSON(w, r) {
		return
	}

	var req updateRequest
	if !api.DecodeJSON(w, r, &req) {
		return
	}

	id := chi.URLParam(r, "id")
	updated, err := h.service.Update(r.Context(), id, domain.UpdateInput{
		Type:        domain.Type(req.Type),
		Amount:      req.Amount,
		Category:    req.Category,
		Description: req.Description,
		Date:        req.Date,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	api.WriteJSON(w, http.StatusOK, fromDomain(updated))
}

func (h *TransactionHandler) delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.service.Delete(r.Context(), id); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TransactionHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var validationErr *domain.ValidationError
	if errors.As(err, &validationErr) {
		violations := make([]api.Violation, len(validationErr.Fields))
		for i, field := range validationErr.Fields {
			violations[i] = api.Violation{Field: field.Field, Reason: field.Reason}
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

	if errors.Is(err, domain.ErrNotFound) {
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

func parseListParams(query url.Values) (domain.ListParams, error) {
	params := domain.ListParams{Limit: service.DefaultListLimit}
	var violations []domain.FieldError

	keys := make([]string, 0, len(query))
	for key := range query {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		switch key {
		case "user_id", "type", "limit", "cursor":
		default:
			violations = append(violations, domain.FieldError{Field: key, Reason: "is not a supported query parameter"})
		}
	}

	params.UserID = query.Get("user_id")
	if query.Has("limit") {
		limit, err := strconv.Atoi(query.Get("limit"))
		if err != nil {
			violations = append(violations, domain.FieldError{Field: "limit", Reason: "must be an integer between 1 and 100"})
		} else {
			params.Limit = limit
		}
	}
	if query.Has("type") {
		transactionType := domain.Type(query.Get("type"))
		if !transactionType.Valid() {
			violations = append(violations, domain.FieldError{Field: "type", Reason: "must be INCOME or EXPENSE"})
		} else {
			params.Type = &transactionType
		}
	}
	if query.Has("cursor") {
		cursor, err := decodeCursor(query.Get("cursor"))
		if err != nil {
			violations = append(violations, domain.FieldError{Field: "cursor", Reason: "must be a valid next_cursor value"})
		} else {
			params.Cursor = &cursor
		}
	}

	if len(violations) > 0 {
		return domain.ListParams{}, &domain.ValidationError{Fields: violations}
	}
	return params, nil
}

func encodeCursor(cursor domain.Cursor) string {
	payload, _ := json.Marshal(cursorPayload{Date: cursor.Date.UTC(), ID: cursor.ID})
	return base64.RawURLEncoding.EncodeToString(payload)
}

func decodeCursor(value string) (domain.Cursor, error) {
	if value == "" || len(value) > 4096 {
		return domain.Cursor{}, errors.New("invalid cursor length")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return domain.Cursor{}, err
	}

	var payload cursorPayload
	if err := json.Unmarshal(decoded, &payload); err != nil {
		return domain.Cursor{}, err
	}
	if payload.ID == "" || payload.Date.IsZero() {
		return domain.Cursor{}, errors.New("incomplete cursor")
	}
	return domain.Cursor{Date: payload.Date.UTC(), ID: strings.TrimSpace(payload.ID)}, nil
}

func fromDomain(t domain.Transaction) transactionResponse {
	return transactionResponse{
		ID:          t.ID,
		UserID:      t.UserID,
		Type:        string(t.Type),
		Amount:      t.Amount,
		Category:    t.Category,
		Description: t.Description,
		Date:        t.Date,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}
