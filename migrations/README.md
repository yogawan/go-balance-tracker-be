# Database Migrations

This directory contains SQL migration files for the PostgreSQL database schema.

## Running Migrations

### Option 1: Using GORM AutoMigrate (Development)
In `cmd/server/main.go`, after connecting to the database:

```go
db.AutoMigrate(&database.Transaction{})
```

This will automatically create the schema based on the GORM models.

### Option 2: Manual SQL Migrations (Production)
Run the SQL files directly on your PostgreSQL database:

```bash
psql $DATABASE_URL -f migrations/001_create_transactions_table.sql
```

Or using a migration tool like `migrate`:

```bash
migrate -path migrations -database $DATABASE_URL up
```

## Migration Files

- `001_create_transactions_table.sql` - Creates initial schema with Transaction table

## Notes

- Migrations are idempotent (safe to run multiple times)
- Always create new migration files for schema changes, don't edit existing ones
- Use `CREATE TABLE IF NOT EXISTS` to handle multiple runs
- Include indexes for optimal query performance
