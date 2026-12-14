package transaction

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lucsky/cuid"
)

const (
	DefaultListLimit = 20
	MaxListLimit     = 100
)

// ErrNotFound indicates that a transaction ID does not exist.
var ErrNotFound = errors.New("transaction not found")

// Repository defines the persistence operations required by Service.
type Repository interface {
	Create(ctx context.Context, transaction Transaction) (Transaction, error)
	GetByID(ctx context.Context, id string) (Transaction, error)
	List(ctx context.Context, params ListParams) ([]Transaction, bool, error)
	Update(ctx context.Context, transaction Transaction) (Transaction, error)
	Delete(ctx context.Context, id string) error
}

// Service contains transaction use cases and delegates persistence to Repository.
type Service struct {
	repository Repository
	now        func() time.Time
	newID      func() (string, error)
}

func NewService(repository Repository) *Service {
	return &Service{
		repository: repository,
		now:        time.Now,
		newID: func() (string, error) {
			return cuid.NewCrypto(rand.Reader)
		},
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Transaction, error) {
	candidate, violations := normalizeInput(
		input.UserID,
		true,
		input.Type,
		input.Amount,
		input.Category,
		input.Description,
		input.Date,
		false,
	)
	if len(violations) > 0 {
		return Transaction{}, &ValidationError{Fields: violations}
	}

	id, err := s.newID()
	if err != nil {
		return Transaction{}, fmt.Errorf("generate transaction id: %w", err)
	}

	now := s.now().UTC()
	candidate.ID = id
	if candidate.Date.IsZero() {
		candidate.Date = now
	}
	candidate.CreatedAt = now
	candidate.UpdatedAt = now

	return s.repository.Create(ctx, candidate)
}

func (s *Service) GetByID(ctx context.Context, id string) (Transaction, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Transaction{}, &ValidationError{Fields: []FieldError{{Field: "id", Reason: "is required"}}}
	}
	return s.repository.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, params ListParams) (ListResult, error) {
	var violations []FieldError
	if params.Limit < 1 || params.Limit > MaxListLimit {
		violations = append(violations, FieldError{Field: "limit", Reason: "must be between 1 and 100"})
	}
	if params.Type != nil && !params.Type.Valid() {
		violations = append(violations, FieldError{Field: "type", Reason: "must be INCOME or EXPENSE"})
	}
	if params.Cursor != nil && (params.Cursor.ID == "" || params.Cursor.Date.IsZero()) {
		violations = append(violations, FieldError{Field: "cursor", Reason: "is invalid"})
	}
	if len(violations) > 0 {
		return ListResult{}, &ValidationError{Fields: violations}
	}

	params.UserID = strings.TrimSpace(params.UserID)
	items, hasMore, err := s.repository.List(ctx, params)
	if err != nil {
		return ListResult{}, err
	}
	if items == nil {
		items = make([]Transaction, 0)
	}

	result := ListResult{Items: items, HasMore: hasMore}
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		result.NextCursor = &Cursor{Date: last.Date, ID: last.ID}
	}
	return result, nil
}

func (s *Service) Update(ctx context.Context, id string, input UpdateInput) (Transaction, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Transaction{}, &ValidationError{Fields: []FieldError{{Field: "id", Reason: "is required"}}}
	}

	candidate, violations := normalizeInput(
		"",
		false,
		input.Type,
		input.Amount,
		input.Category,
		input.Description,
		input.Date,
		true,
	)
	if len(violations) > 0 {
		return Transaction{}, &ValidationError{Fields: violations}
	}

	candidate.ID = id
	candidate.UpdatedAt = s.now().UTC()
	return s.repository.Update(ctx, candidate)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return &ValidationError{Fields: []FieldError{{Field: "id", Reason: "is required"}}}
	}
	return s.repository.Delete(ctx, id)
}
