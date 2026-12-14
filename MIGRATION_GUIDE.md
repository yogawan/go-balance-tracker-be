# Migration Guide: Old Structure → New Go Stack

## Changes Made

### 1. **Dependencies Updated** (go.mod)
- **Added**: `github.com/go-chi/chi/v5` (HTTP router)
- **Added**: `gorm.io/gorm` & `gorm.io/driver/postgres` (ORM)
- **Removed**: Direct pgx usage in favor of GORM abstraction

### 2. **Directory Restructuring**

**Old structure**:
```
internal/
├── api/           # Shared utilities
├── transaction/   # Domain + handlers (mixed)
```

**New structure**:
```
cmd/
├── server/        # Application entry point
config/            # Configuration management
internal/
├── domain/        # Business models & logic
├── database/      # GORM models (schema)
├── repository/    # Data access layer
├── service/       # Business logic layer
├── handler/       # HTTP handlers
└── middleware/    # HTTP middleware
pkg/
└── api/           # Shared utilities
```

### 3. **Layer Separation**

| Layer | Old | New |
|-------|-----|-----|
| **Domain Models** | `transaction/model.go` | `domain/transaction.go` |
| **Data Access** | `transaction/postgres.go` (raw SQL) | `repository/transaction.go` (GORM) |
| **Business Logic** | `transaction/service.go` | `service/transaction.go` |
| **HTTP Handlers** | `transaction/handler.go` (net/http) | `handler/transaction.go` (Chi) |
| **Configuration** | Inline in main.go | `config/config.go` |

### 4. **HTTP Router Change**
- **Old**: `net/http.ServeMux` (standard library)
- **New**: `chi` (more powerful, middleware-friendly)

### 5. **Database Access Change**
- **Old**: `github.com/jackc/pgx` (raw SQL queries)
- **New**: `gorm.io/gorm` (ORM with query builder)

## Running the Application

### Old Way
```bash
go run main.go
```

### New Way
```bash
go run ./cmd/server
```

## Migration Steps for Custom Code

If you have custom endpoints or handlers:

1. **Create domain model** in `internal/domain/`
2. **Create GORM model** in `internal/database/`
3. **Create repository** in `internal/repository/` with GORM queries
4. **Create service** in `internal/service/` for business logic
5. **Create handler** in `internal/handler/` with Chi routes
6. **Register handler** in `cmd/server/main.go`

## Example: Adding a New Entity (User)

```go
// 1. Domain model (internal/domain/user.go)
type User struct {
    ID    string
    Email string
}

// 2. Database model (internal/database/models.go - add to this file)
type User struct {
    ID    string `gorm:"primaryKey"`
    Email string
}

// 3. Repository (internal/repository/user.go)
type UserRepository struct{ db *gorm.DB }
func (r *UserRepository) GetByID(ctx context.Context, id string) (domain.User, error) {
    // GORM query
}

// 4. Service (internal/service/user.go)
type UserService struct{ repo *UserRepository }

// 5. Handler (internal/handler/user.go)
type UserHandler struct{ service *UserService }
func (h *UserHandler) Register(r chi.Router) {
    r.Get("/users/{id}", h.get)
}

// 6. Register in cmd/server/main.go
userHandler := handler.NewUserHandler(userService)
v1.Mount("/users", userHandler)
```

## Database Migrations

GORM supports auto-migration. Update `cmd/server/main.go` after connecting:

```go
db.AutoMigrate(&database.Transaction{})
```

Or use Prisma migrations if you want to keep them separate.

## Configuration

Create `.env` file:
```
DATABASE_URL=postgresql://user:password@localhost:5432/balance_tracker
PORT=8080
```

## Testing

The new structure makes testing easier:

```go
// Mock repository for unit tests
type mockRepository struct{}
func (m *mockRepository) GetByID(ctx context.Context, id string) (domain.Transaction, error) {
    // Return test data
}

// Service layer is now independently testable
service := service.NewTransactionService(mockRepository)
```

## Rollback

Old code is still present in `internal/transaction/` if needed. You can gradually migrate endpoints.
