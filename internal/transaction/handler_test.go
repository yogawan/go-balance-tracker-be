package transaction

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"go-balance-tracker-be/internal/api"
)

var testNow = time.Date(2026, time.December, 14, 9, 0, 0, 0, time.UTC)

type memoryRepository struct {
	items map[string]Transaction
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{items: make(map[string]Transaction)}
}

func (r *memoryRepository) Create(_ context.Context, transaction Transaction) (Transaction, error) {
	r.items[transaction.ID] = transaction
	return transaction, nil
}

func (r *memoryRepository) GetByID(_ context.Context, id string) (Transaction, error) {
	transaction, ok := r.items[id]
	if !ok {
		return Transaction{}, ErrNotFound
	}
	return transaction, nil
}

func (r *memoryRepository) List(_ context.Context, params ListParams) ([]Transaction, bool, error) {
	items := make([]Transaction, 0, len(r.items))
	for _, item := range r.items {
		if params.UserID != "" && item.UserID != params.UserID {
			continue
		}
		if params.Type != nil && item.Type != *params.Type {
			continue
		}
		if params.Cursor != nil {
			afterCursor := item.Date.Before(params.Cursor.Date) ||
				(item.Date.Equal(params.Cursor.Date) && item.ID < params.Cursor.ID)
			if !afterCursor {
				continue
			}
		}
		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Date.Equal(items[j].Date) {
			return items[i].ID > items[j].ID
		}
		return items[i].Date.After(items[j].Date)
	})

	if len(items) > params.Limit {
		return items[:params.Limit], true, nil
	}
	return items, false, nil
}

func (r *memoryRepository) Update(_ context.Context, transaction Transaction) (Transaction, error) {
	existing, ok := r.items[transaction.ID]
	if !ok {
		return Transaction{}, ErrNotFound
	}
	transaction.UserID = existing.UserID
	transaction.CreatedAt = existing.CreatedAt
	r.items[transaction.ID] = transaction
	return transaction, nil
}

func (r *memoryRepository) Delete(_ context.Context, id string) error {
	delete(r.items, id)
	return nil
}

func newTestHandler(t *testing.T) (http.Handler, *memoryRepository) {
	t.Helper()

	repository := newMemoryRepository()
	service := NewService(repository)
	service.now = func() time.Time { return testNow }
	counter := 0
	service.newID = func() (string, error) {
		counter++
		return fmt.Sprintf("tx-%03d", counter), nil
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(service, logger)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	return api.Recover(api.AcceptJSON(mux), logger), repository
}

func request(
	t *testing.T,
	handler http.Handler,
	method string,
	path string,
	body string,
	contentType string,
	accept string,
) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

func decodeTransaction(t *testing.T, recorder *httptest.ResponseRecorder) Transaction {
	t.Helper()
	var transaction Transaction
	if err := json.Unmarshal(recorder.Body.Bytes(), &transaction); err != nil {
		t.Fatalf("decode transaction: %v; body=%s", err, recorder.Body.String())
	}
	return transaction
}

func decodeProblem(t *testing.T, recorder *httptest.ResponseRecorder) api.Problem {
	t.Helper()
	var problem api.Problem
	if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
		t.Fatalf("decode problem: %v; body=%s", err, recorder.Body.String())
	}
	return problem
}

func TestCreateAndGetTransaction(t *testing.T) {
	handler, _ := newTestHandler(t)

	recorder := request(
		t,
		handler,
		http.MethodPost,
		"/v1/transactions",
		`{"user_id":"user_1","type":"EXPENSE","amount":"125000.5","category":" Food ","description":" Lunch ","date":"2026-12-13T08:30:00Z"}`,
		"application/json",
		"application/json",
	)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d; body=%s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	if location := recorder.Header().Get("Location"); location != "/v1/transactions/tx-001" {
		t.Errorf("Location = %q", location)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q", contentType)
	}

	created := decodeTransaction(t, recorder)
	if created.ID != "tx-001" {
		t.Errorf("ID = %q", created.ID)
	}
	if created.Amount != "125000.50" {
		t.Errorf("Amount = %q, want canonical decimal", created.Amount)
	}
	if created.Category != "Food" {
		t.Errorf("Category = %q, want trimmed value", created.Category)
	}
	if created.Description == nil || *created.Description != "Lunch" {
		t.Errorf("Description = %v", created.Description)
	}
	if !created.Date.Equal(time.Date(2026, time.December, 13, 8, 30, 0, 0, time.UTC)) {
		t.Errorf("Date = %s", created.Date)
	}
	if !created.CreatedAt.Equal(testNow) || !created.UpdatedAt.Equal(testNow) {
		t.Errorf("timestamps = %s / %s", created.CreatedAt, created.UpdatedAt)
	}

	recorder = request(t, handler, http.MethodGet, "/v1/transactions/tx-001", "", "", "application/json")
	if recorder.Code != http.StatusOK {
		t.Fatalf("get status = %d; body=%s", recorder.Code, recorder.Body.String())
	}
	got := decodeTransaction(t, recorder)
	if got.ID != created.ID || got.Amount != created.Amount {
		t.Errorf("get returned %+v", got)
	}
}

func TestUpdateAndDeleteTransaction(t *testing.T) {
	handler, _ := newTestHandler(t)

	recorder := request(
		t,
		handler,
		http.MethodPost,
		"/v1/transactions",
		`{"user_id":"user_1","type":"EXPENSE","amount":"10","category":"Food"}`,
		"application/json",
		"application/json",
	)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status = %d; body=%s", recorder.Code, recorder.Body.String())
	}

	recorder = request(
		t,
		handler,
		http.MethodPut,
		"/v1/transactions/tx-001",
		`{"type":"INCOME","amount":"99.9","category":" Salary ","description":null,"date":"2026-12-14T01:00:00Z"}`,
		"application/json",
		"application/json",
	)
	if recorder.Code != http.StatusOK {
		t.Fatalf("update status = %d; body=%s", recorder.Code, recorder.Body.String())
	}
	updated := decodeTransaction(t, recorder)
	if updated.UserID != "user_1" {
		t.Errorf("UserID changed to %q", updated.UserID)
	}
	if updated.Type != TypeIncome || updated.Amount != "99.90" || updated.Category != "Salary" {
		t.Errorf("updated fields = %+v", updated)
	}
	if updated.Description != nil {
		t.Errorf("Description = %v, want nil", updated.Description)
	}

	recorder = request(
		t,
		handler,
		http.MethodPut,
		"/v1/transactions/tx-001",
		`{"type":"INCOME","amount":"10","category":"Salary"}`,
		"application/json",
		"application/json",
	)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("update without date status = %d", recorder.Code)
	}

	for attempt := 1; attempt <= 2; attempt++ {
		recorder = request(t, handler, http.MethodDelete, "/v1/transactions/tx-001", "", "", "application/json")
		if recorder.Code != http.StatusNoContent {
			t.Fatalf("delete attempt %d status = %d; body=%s", attempt, recorder.Code, recorder.Body.String())
		}
		if recorder.Body.Len() != 0 {
			t.Errorf("delete response body = %q", recorder.Body.String())
		}
	}

	recorder = request(t, handler, http.MethodGet, "/v1/transactions/tx-001", "", "", "application/json")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("get deleted status = %d", recorder.Code)
	}
}

func TestValidationAndProtocolErrors(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		path        string
		body        string
		contentType string
		accept      string
		wantStatus  int
		wantCode    string
		wantAllow   string
	}{
		{
			name:        "invalid amount and type",
			method:      http.MethodPost,
			path:        "/v1/transactions",
			body:        `{"user_id":"user_1","type":"TRANSFER","amount":"0","category":""}`,
			contentType: "application/json",
			wantStatus:  http.StatusUnprocessableEntity,
			wantCode:    "validation_error",
		},
		{
			name:        "numeric amount is rejected",
			method:      http.MethodPost,
			path:        "/v1/transactions",
			body:        `{"user_id":"user_1","type":"EXPENSE","amount":10,"category":"Food"}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
			wantCode:    "malformed_request",
		},
		{
			name:        "unknown JSON field",
			method:      http.MethodPost,
			path:        "/v1/transactions",
			body:        `{"user_id":"user_1","type":"EXPENSE","amount":"10","category":"Food","unknown":true}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
			wantCode:    "malformed_request",
		},
		{
			name:        "malformed JSON",
			method:      http.MethodPost,
			path:        "/v1/transactions",
			body:        `{`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
			wantCode:    "malformed_request",
		},
		{
			name:        "wrong content type",
			method:      http.MethodPost,
			path:        "/v1/transactions",
			body:        `{}`,
			contentType: "text/plain",
			wantStatus:  http.StatusUnsupportedMediaType,
			wantCode:    "unsupported_media_type",
		},
		{
			name:       "invalid list limit",
			method:     http.MethodGet,
			path:       "/v1/transactions?limit=101",
			accept:     "application/json",
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "validation_error",
		},
		{
			name:       "unknown query parameter",
			method:     http.MethodGet,
			path:       "/v1/transactions?sort=amount",
			accept:     "application/json",
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "validation_error",
		},
		{
			name:       "not found",
			method:     http.MethodGet,
			path:       "/v1/transactions/missing",
			accept:     "application/json",
			wantStatus: http.StatusNotFound,
			wantCode:   "not_found",
		},
		{
			name:       "method not allowed",
			method:     http.MethodPatch,
			path:       "/v1/transactions/tx-001",
			accept:     "application/json",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "method_not_allowed",
			wantAllow:  "GET, PUT, DELETE",
		},
		{
			name:       "unacceptable response type",
			method:     http.MethodGet,
			path:       "/v1/transactions",
			accept:     "text/plain",
			wantStatus: http.StatusNotAcceptable,
			wantCode:   "not_acceptable",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler, _ := newTestHandler(t)
			recorder := request(
				t,
				handler,
				test.method,
				test.path,
				test.body,
				test.contentType,
				test.accept,
			)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if contentType := recorder.Header().Get("Content-Type"); contentType != "application/problem+json; charset=utf-8" {
				t.Errorf("Content-Type = %q", contentType)
			}
			problem := decodeProblem(t, recorder)
			if problem.Code != test.wantCode {
				t.Errorf("code = %q, want %q", problem.Code, test.wantCode)
			}
			if problem.Status != test.wantStatus {
				t.Errorf("problem status = %d", problem.Status)
			}
			if test.wantAllow != "" && recorder.Header().Get("Allow") != test.wantAllow {
				t.Errorf("Allow = %q, want %q", recorder.Header().Get("Allow"), test.wantAllow)
			}
			if test.wantStatus == http.StatusUnprocessableEntity && len(problem.Errors) == 0 {
				t.Error("validation problem has no field errors")
			}
		})
	}
}

func TestListPagination(t *testing.T) {
	handler, _ := newTestHandler(t)

	transactions := []string{
		`{"user_id":"user_1","type":"EXPENSE","amount":"10","category":"A","date":"2026-12-10T08:00:00Z"}`,
		`{"user_id":"user_1","type":"EXPENSE","amount":"20","category":"B","date":"2026-12-12T08:00:00Z"}`,
		`{"user_id":"user_1","type":"INCOME","amount":"30","category":"C","date":"2026-12-11T08:00:00Z"}`,
	}
	for _, body := range transactions {
		recorder := request(t, handler, http.MethodPost, "/v1/transactions", body, "application/json", "application/json")
		if recorder.Code != http.StatusCreated {
			t.Fatalf("seed status = %d; body=%s", recorder.Code, recorder.Body.String())
		}
	}

	recorder := request(t, handler, http.MethodGet, "/v1/transactions?limit=2", "", "", "application/json")
	if recorder.Code != http.StatusOK {
		t.Fatalf("first page status = %d; body=%s", recorder.Code, recorder.Body.String())
	}
	var firstPage listResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &firstPage); err != nil {
		t.Fatalf("decode first page: %v", err)
	}
	if len(firstPage.Items) != 2 || !firstPage.HasMore || firstPage.NextCursor == "" {
		t.Fatalf("first page = %+v", firstPage)
	}
	if firstPage.Items[0].Category != "B" || firstPage.Items[1].Category != "C" {
		t.Errorf("first page order = %q, %q", firstPage.Items[0].Category, firstPage.Items[1].Category)
	}

	secondPagePath := "/v1/transactions?limit=2&cursor=" + url.QueryEscape(firstPage.NextCursor)
	recorder = request(t, handler, http.MethodGet, secondPagePath, "", "", "application/json")
	if recorder.Code != http.StatusOK {
		t.Fatalf("second page status = %d; body=%s", recorder.Code, recorder.Body.String())
	}
	var secondPage listResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &secondPage); err != nil {
		t.Fatalf("decode second page: %v", err)
	}
	if len(secondPage.Items) != 1 || secondPage.HasMore || secondPage.NextCursor != "" {
		t.Fatalf("second page = %+v", secondPage)
	}
	if secondPage.Items[0].Category != "A" {
		t.Errorf("second page item = %q", secondPage.Items[0].Category)
	}

	recorder = request(t, handler, http.MethodGet, "/v1/transactions?type=INCOME", "", "", "application/json")
	if recorder.Code != http.StatusOK {
		t.Fatalf("filter status = %d; body=%s", recorder.Code, recorder.Body.String())
	}
	var filtered listResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &filtered); err != nil {
		t.Fatalf("decode filtered page: %v", err)
	}
	if len(filtered.Items) != 1 || filtered.Items[0].Type != TypeIncome {
		t.Errorf("filtered page = %+v", filtered)
	}
}

func TestRealHTTPServer(t *testing.T) {
	handler, _ := newTestHandler(t)
	server := httptest.NewServer(handler)
	defer server.Close()

	response, err := server.Client().Post(
		server.URL+"/v1/transactions",
		"application/json",
		strings.NewReader(`{"user_id":"user_1","type":"INCOME","amount":"50","category":"Bonus"}`),
	)
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("status = %d; body=%s", response.StatusCode, body)
	}

	location := response.Header.Get("Location")
	getResponse, err := server.Client().Get(server.URL + location)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer getResponse.Body.Close()
	if getResponse.StatusCode != http.StatusOK {
		t.Fatalf("GET status = %d", getResponse.StatusCode)
	}
	if contentType := getResponse.Header.Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Errorf("GET Content-Type = %q", contentType)
	}

	var transaction Transaction
	if err := json.NewDecoder(getResponse.Body).Decode(&transaction); err != nil {
		t.Fatalf("decode GET response: %v", err)
	}
	if transaction.ID != "tx-001" || transaction.Category != "Bonus" {
		t.Errorf("GET transaction = %+v", transaction)
	}
}
