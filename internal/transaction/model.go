package transaction

import (
	"regexp"
	"strings"
	"time"
)

// Type is the transaction type stored by the Prisma TransactionType enum.
type Type string

const (
	TypeIncome  Type = "INCOME"
	TypeExpense Type = "EXPENSE"
)

// Valid reports whether the value is supported by the Prisma enum.
func (t Type) Valid() bool {
	return t == TypeIncome || t == TypeExpense
}

// Transaction is the API representation of the Prisma Transaction model.
// Amount is a string to preserve the precision of NUMERIC(15,2).
type Transaction struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Type        Type      `json:"type"`
	Amount      string    `json:"amount"`
	Category    string    `json:"category"`
	Description *string   `json:"description"`
	Date        time.Time `json:"date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateInput contains the fields accepted when creating a transaction.
type CreateInput struct {
	UserID      string
	Type        Type
	Amount      string
	Category    string
	Description *string
	Date        *time.Time
}

// UpdateInput contains all mutable fields for a full replacement.
type UpdateInput struct {
	Type        Type
	Amount      string
	Category    string
	Description *string
	Date        *time.Time
}

// FieldError is a transport-independent field validation error.
type FieldError struct {
	Field  string
	Reason string
}

// ValidationError groups all validation failures in one response.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return "transaction validation failed"
}

// Cursor identifies the last item in a descending date/id result set.
type Cursor struct {
	Date time.Time
	ID   string
}

// ListParams contains validated filters and cursor pagination settings.
type ListParams struct {
	UserID string
	Type   *Type
	Limit  int
	Cursor *Cursor
}

// ListResult contains one page and the cursor for the following page.
type ListResult struct {
	Items      []Transaction
	NextCursor *Cursor
	HasMore    bool
}

var amountPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,12})(\.[0-9]{1,2})?$`)

func normalizeInput(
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

	normalizedAmount, validAmount := normalizeAmount(strings.TrimSpace(amount))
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

func normalizeAmount(amount string) (string, bool) {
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
