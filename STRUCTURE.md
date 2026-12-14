# Project Structure

```
go-balance-tracker-be/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point with Chi & GORM
├── config/
│   └── config.go                # Configuration management
├── internal/
│   ├── domain/
│   │   └── transaction.go       # Domain models and business logic
│   ├── database/
│   │   └── models.go            # GORM models for database schema
│   ├── repository/
│   │   └── transaction.go       # Data access layer with GORM
│   ├── service/
│   │   └── transaction.go       # Business logic and use cases
│   ├── handler/
│   │   └── transaction.go       # HTTP handlers for Chi router
│   └── middleware/
│       └── middleware.go        # HTTP middleware (error recovery, content negotiation)
├── pkg/
│   └── api/
│       └── response.go          # Shared API utilities (JSON, Problem+JSON responses)
└── go.mod                       # Go dependencies (Chi, GORM, etc)
```

## Layer Architecture

- **Domain Layer** (`internal/domain/`): Pure business logic, models, and validation rules
- **Repository Layer** (`internal/repository/`): Database access with GORM
- **Service Layer** (`internal/service/`): Use cases and orchestration
- **Handler Layer** (`internal/handler/`): HTTP request/response handling with Chi
- **Config Layer** (`config/`): Environment configuration
- **API Utilities** (`pkg/api/`): Shared response formatting

## Running the Application

```bash
go run ./cmd/server
```

## Tech Stack

- **Language**: Go 1.25+
- **HTTP Router**: Chi v5
- **ORM**: GORM with PostgreSQL driver
- **Database**: PostgreSQL (Neon serverless)
- **Configuration**: Environment variables via godotenv

## Environment Variables

- `DATABASE_URL`: PostgreSQL connection string (required)
- `PORT`: Server port (default: 8080)
