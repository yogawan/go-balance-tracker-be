package repository

import (
	"context"
	"errors"

	"go-balance-tracker-be/internal/database"
	"go-balance-tracker-be/internal/domain"
	"gorm.io/gorm"
)

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(ctx context.Context, t domain.Transaction) (domain.Transaction, error) {
	dbModel := &database.Transaction{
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

	if err := r.db.WithContext(ctx).Create(dbModel).Error; err != nil {
		return domain.Transaction{}, err
	}

	return domainFromDB(dbModel), nil
}

func (r *TransactionRepository) GetByID(ctx context.Context, id string) (domain.Transaction, error) {
	var dbModel database.Transaction
	if err := r.db.WithContext(ctx).First(&dbModel, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Transaction{}, domain.ErrNotFound
		}
		return domain.Transaction{}, err
	}
	return domainFromDB(&dbModel), nil
}

func (r *TransactionRepository) List(ctx context.Context, params domain.ListParams) ([]domain.Transaction, bool, error) {
	var dbModels []database.Transaction
	query := r.db.WithContext(ctx).Where("user_id = ?", params.UserID)

	if params.Type != nil {
		query = query.Where("type = ?", string(*params.Type))
	}

	if params.Cursor != nil {
		query = query.Where("(date, id) < (?, ?)", params.Cursor.Date, params.Cursor.ID)
	}

	query = query.Order("date DESC, id DESC").Limit(params.Limit + 1)

	if err := query.Find(&dbModels).Error; err != nil {
		return nil, false, err
	}

	hasMore := len(dbModels) > params.Limit
	if hasMore {
		dbModels = dbModels[:params.Limit]
	}

	result := make([]domain.Transaction, len(dbModels))
	for i, model := range dbModels {
		result[i] = domainFromDB(&model)
	}

	return result, hasMore, nil
}

func (r *TransactionRepository) Update(ctx context.Context, t domain.Transaction) (domain.Transaction, error) {
	existing, err := r.GetByID(ctx, t.ID)
	if err != nil {
		return domain.Transaction{}, err
	}

	update := map[string]interface{}{
		"type":        string(t.Type),
		"amount":      t.Amount,
		"category":    t.Category,
		"description": t.Description,
		"date":        t.Date,
		"updated_at":  t.UpdatedAt,
	}

	if err := r.db.WithContext(ctx).Model(&database.Transaction{}).Where("id = ?", t.ID).Updates(update).Error; err != nil {
		return domain.Transaction{}, err
	}

	return domain.Transaction{
		ID:          existing.ID,
		UserID:      existing.UserID,
		Type:        domain.Type(t.Type),
		Amount:      t.Amount,
		Category:    t.Category,
		Description: t.Description,
		Date:        t.Date,
		CreatedAt:   existing.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}, nil
}

func (r *TransactionRepository) Delete(ctx context.Context, id string) error {
	if err := r.db.WithContext(ctx).Delete(&database.Transaction{}, "id = ?", id).Error; err != nil {
		return err
	}
	return nil
}

// ErrNotFound indicates transaction not found.
var ErrNotFound = domain.ErrNotFound

func domainFromDB(db *database.Transaction) domain.Transaction {
	return domain.Transaction{
		ID:          db.ID,
		UserID:      db.UserID,
		Type:        domain.Type(db.Type),
		Amount:      db.Amount,
		Category:    db.Category,
		Description: db.Description,
		Date:        db.Date,
		CreatedAt:   db.CreatedAt,
		UpdatedAt:   db.UpdatedAt,
	}
}
