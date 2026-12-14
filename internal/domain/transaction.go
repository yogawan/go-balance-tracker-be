package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

var ErrNotFound = errors.New("transaction not found")

type Type string

const (
	TypeIncome  Type = "INCOME"
	TypeExpense Type = "EXPENSE"
)

func (t Type) Valid() bool {
	return t == TypeIncome || t == TypeExpense
}

type Transaction struct {
	ID          string
	UserID      string
	Type        Type
	Amount      string
	Category    string
	Description *string
	Date        time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateInput struct {
	UserID      string
	Type        Type
	Amount      string
	Category    string
	Description *string
	Date        *time.Time
}

type UpdateInput struct {
	Type        Type
	Amount      string
	Category    string
	Description *string
	Date        *time.Time
}

type FieldError struct {
	Field  string
	Reason string
}

type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return "transaction validation failed"
}

type Cursor struct {
	Date time.Time
	ID   string
}

type ListParams struct {
	UserID string
	Type   *Type
	Limit  int
	Cursor *Cursor
}

type ListResult struct {
	Items      []Transaction
	NextCursor *Cursor
	HasMore    bool
}

var amountPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,12})(\.[0-9]{1,2})?$`)

func NormalizeInput(
	userID string,
	requireUserID bool,
	transactionType Type,
	amount string,
	category string,
	description *string,
	date *time.Time,
	requireDate bool,
) (Transaction, []FieldError) {
	var result Transaction
	var violations []FieldError

	result.UserID = strings.TrimSpace(userID)
	if requireUserID && result.UserID == "" {
		violations = append(violations, FieldError{Field: "user_id", Reason: "is required"})
	}

	result.Type = transactionType
	if !transactionType.Valid() {
		violations = append(violations, FieldError{Field: "type", Reason: "must be INCOME or EXPENSE"})
	}

	normalizedAmount, validAmount := NormalizeAmount(strings.TrimSpace(amount))
	if !validAmount {
		violations = append(violations, FieldError{
			Field:  "amount",
			Reason: "must be greater than zero and match DECIMAL(15,2), for example 125000.50",
		})
	} else {
		result.Amount = normalizedAmount
	}

	result.Category = strings.TrimSpace(category)
	if result.Category == "" {
		violations = append(violations, FieldError{Field: "category", Reason: "is required"})
	}

	if description != nil {
		normalizedDescription := strings.TrimSpace(*description)
		if normalizedDescription != "" {
			result.Description = &normalizedDescription
		}
	}

	if requireDate && date == nil {
		violations = append(violations, FieldError{Field: "date", Reason: "is required"})
	} else if date != nil {
		if date.IsZero() {
			violations = append(violations, FieldError{Field: "date", Reason: "must be a valid RFC 3339 timestamp"})
		} else {
			result.Date = date.UTC()
		}
	}

	return result, violations
}

func NormalizeAmount(amount string) (string, bool) {
	if !amountPattern.MatchString(amount) {
		return "", false
	}

	integerPart, fractionalPart, hasFraction := strings.Cut(amount, ".")
	if !hasFraction {
		fractionalPart = ""
	}
	for len(fractionalPart) < 2 {
		fractionalPart += "0"
	}

	if integerPart == "0" && fractionalPart == "00" {
		return "", false
	}
	return integerPart + "." + fractionalPart, true
}
