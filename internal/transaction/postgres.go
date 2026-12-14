package transaction

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

const transactionColumns = `"id", "userId", "type", "amount", "category", "description", "date", "createdAt", "updatedAt"`

// PostgresRepository persists transactions in the tables managed by Prisma.
type PostgresRepository struct {
	database *sql.DB
}

func NewPostgresRepository(database *sql.DB) *PostgresRepository {
	return &PostgresRepository{database: database}
}

func (r *PostgresRepository) Create(ctx context.Context, transaction Transaction) (Transaction, error) {
	amount, err := numericAmount(transaction.Amount)
	if err != nil {
		return Transaction{}, err
	}

	query := `INSERT INTO "Transaction"
		("id", "userId", "type", "amount", "category", "description", "date", "createdAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING ` + transactionColumns

	row := r.database.QueryRowContext(
		ctx,
		query,
		transaction.ID,
		transaction.UserID,
		string(transaction.Type),
		amount,
		transaction.Category,
		nullableString(transaction.Description),
		transaction.Date,
		transaction.CreatedAt,
		transaction.UpdatedAt,
	)
	return scanTransaction(row)
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (Transaction, error) {
	query := `SELECT ` + transactionColumns + ` FROM "Transaction" WHERE "id" = $1`
	transaction, err := scanTransaction(r.database.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	return transaction, err
}

func (r *PostgresRepository) List(ctx context.Context, params ListParams) ([]Transaction, bool, error) {
	conditions := make([]string, 0, 3)
	arguments := make([]any, 0, 5)

	if params.UserID != "" {
		arguments = append(arguments, params.UserID)
		conditions = append(conditions, fmt.Sprintf(`"userId" = $%d`, len(arguments)))
	}
	if params.Type != nil {
		arguments = append(arguments, string(*params.Type))
		conditions = append(conditions, fmt.Sprintf(`"type" = $%d`, len(arguments)))
	}
	if params.Cursor != nil {
		datePosition := len(arguments) + 1
		arguments = append(arguments, params.Cursor.Date)
		idPosition := len(arguments) + 1
		arguments = append(arguments, params.Cursor.ID)
		conditions = append(conditions, fmt.Sprintf(
			`("date" < $%d OR ("date" = $%d AND "id" < $%d))`,
			datePosition,
			datePosition,
			idPosition,
		))
	}

	query := `SELECT ` + transactionColumns + ` FROM "Transaction"`
	if len(conditions) > 0 {
		query += ` WHERE ` + strings.Join(conditions, ` AND `)
	}
	arguments = append(arguments, params.Limit+1)
	query += fmt.Sprintf(` ORDER BY "date" DESC, "id" DESC LIMIT $%d`, len(arguments))

	rows, err := r.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	items := make([]Transaction, 0, params.Limit)
	for rows.Next() {
		item, err := scanTransaction(rows)
		if err != nil {
			return nil, false, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	hasMore := len(items) > params.Limit
	if hasMore {
		items = items[:params.Limit]
	}
	return items, hasMore, nil
}

func (r *PostgresRepository) Update(ctx context.Context, transaction Transaction) (Transaction, error) {
	amount, err := numericAmount(transaction.Amount)
	if err != nil {
		return Transaction{}, err
	}

	query := `UPDATE "Transaction"
		SET "type" = $2,
			"amount" = $3,
			"category" = $4,
			"description" = $5,
			"date" = $6,
			"updatedAt" = $7
		WHERE "id" = $1
		RETURNING ` + transactionColumns

	row := r.database.QueryRowContext(
		ctx,
		query,
		transaction.ID,
		string(transaction.Type),
		amount,
		transaction.Category,
		nullableString(transaction.Description),
		transaction.Date,
		transaction.UpdatedAt,
	)
	updated, err := scanTransaction(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	return updated, err
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) error {
	_, err := r.database.ExecContext(ctx, `DELETE FROM "Transaction" WHERE "id" = $1`, id)
	return err
}

type rowScanner interface {
	Scan(destinations ...any) error
}

func scanTransaction(scanner rowScanner) (Transaction, error) {
	var transaction Transaction
	var transactionType string
	var description sql.NullString

	err := scanner.Scan(
		&transaction.ID,
		&transaction.UserID,
		&transactionType,
		&transaction.Amount,
		&transaction.Category,
		&description,
		&transaction.Date,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
	)
	if err != nil {
		return Transaction{}, err
	}

	transaction.Type = Type(transactionType)
	if description.Valid {
		value := description.String
		transaction.Description = &value
	}
	transaction.Date = transaction.Date.UTC()
	transaction.CreatedAt = transaction.CreatedAt.UTC()
	transaction.UpdatedAt = transaction.UpdatedAt.UTC()
	return transaction, nil
}

func nullableString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func numericAmount(value string) (pgtype.Numeric, error) {
	var amount pgtype.Numeric
	if err := amount.Scan(value); err != nil {
		return pgtype.Numeric{}, fmt.Errorf("encode decimal amount: %w", err)
	}
	return amount, nil
}
