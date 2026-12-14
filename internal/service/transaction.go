package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/lucsky/cuid"
	"go-balance-tracker-be/internal/domain"
)

const (
	DefaultListLimit = 20
	MaxListLimit     = 100
)

type TransactionRepository interface {
	Create(ctx context.Context, t domain.Transaction) (domain.Transaction, error)
	GetByID(ctx context.Context, id string) (domain.Transaction, error)
	List(ctx context.Context, params domain.ListParams) ([]domain.Transaction, bool, error)
	Update(ctx context.Context, t domain.Transaction) (domain.Transaction, error)
	Delete(ctx context.Context, id string) error
}

type TransactionService struct {
	repository TransactionRepository
	now        func() time.Time
	newID      func() (string, error)
}

func NewTransactionService(repository TransactionRepository) *TransactionService {
	return &TransactionService{
		repository: repository,
		now:        time.Now,
		newID: func() (string, error) {
			return cuid.NewCrypto(rand.Reader)
		},
	}
}

func (s *TransactionService) Create(ctx context.Context, input domain.CreateInput) (domain.Transaction, error) {
	candidate, violations := domain.NormalizeInput(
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
		return domain.Transaction{}, &domain.ValidationError{Fields: violations}
	}

	id, err := s.newID()
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("generate transaction id: %w", err)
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

func (s *TransactionService) GetByID(ctx context.Context, id string) (domain.Transaction, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Transaction{}, &domain.ValidationError{Fields: []domain.FieldError{{Field: "id", Reason: "is required"}}}
	}
	return s.repository.GetByID(ctx, id)
}

func (s *TransactionService) List(ctx context.Context, params domain.ListParams) (domain.ListResult, error) {
	var violations []domain.FieldError
	if params.Limit < 1 || params.Limit > MaxListLimit {
		violations = append(violations, domain.FieldError{Field: "limit", Reason: "must be between 1 and 100"})
	}
	if params.Type != nil && !params.Type.Valid() {
		violations = append(violations, domain.FieldError{Field: "type", Reason: "must be INCOME or EXPENSE"})
	}
	if params.Cursor != nil && (params.Cursor.ID == "" || params.Cursor.Date.IsZero()) {
		violations = append(violations, domain.FieldError{Field: "cursor", Reason: "is invalid"})
	}
	if len(violations) > 0 {
		return domain.ListResult{}, &domain.ValidationError{Fields: violations}
	}

	params.UserID = strings.TrimSpace(params.UserID)
	items, hasMore, err := s.repository.List(ctx, params)
	if err != nil {
		return domain.ListResult{}, err
	}
	if items == nil {
		items = make([]domain.Transaction, 0)
	}

	result := domain.ListResult{Items: items, HasMore: hasMore}
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		result.NextCursor = &domain.Cursor{Date: last.Date, ID: last.ID}
	}
	return result, nil
}

func (s *TransactionService) Update(ctx context.Context, id string, input domain.UpdateInput) (domain.Transaction, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Transaction{}, &domain.ValidationError{Fields: []domain.FieldError{{Field: "id", Reason: "is required"}}}
	}

	candidate, violations := domain.NormalizeInput(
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
		return domain.Transaction{}, &domain.ValidationError{Fields: violations}
	}

	candidate.ID = id
	candidate.UpdatedAt = s.now().UTC()
	return s.repository.Update(ctx, candidate)
}

func (s *TransactionService) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return &domain.ValidationError{Fields: []domain.FieldError{{Field: "id", Reason: "is required"}}}
	}
	return s.repository.Delete(ctx, id)
}
