package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"

	"go-balance-tracker-be/config"
	"go-balance-tracker-be/internal/api"
	"go-balance-tracker-be/internal/database"
	"go-balance-tracker-be/internal/handler"
	mw "go-balance-tracker-be/internal/middleware"
	"go-balance-tracker-be/internal/repository"
	"go-balance-tracker-be/internal/service"
	pkgapi "go-balance-tracker-be/pkg/api"

	_ "github.com/joho/godotenv/autoload"
)

type statusResponse struct {
	Status string `json:"status"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: false,
		},
	})
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer sqlDB.Close()

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelStartup()
	if err := sqlDB.PingContext(startupCtx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	if err := runMigrations(db); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	txnRepo := repository.NewTransactionRepository(db)
	txnService := service.NewTransactionService(txnRepo)
	txnHandler := handler.NewTransactionHandler(txnService, logger)
	docsHandler := handler.NewDocsHandler()

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(mw.RecoverPanic(logger))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		pkgapi.WriteJSON(w, http.StatusOK, statusResponse{Status: "ok"})
	})

	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(ctx); err != nil {
			logger.Error("readiness check failed", "error", err)
			pkgapi.WriteProblem(w, http.StatusServiceUnavailable, "not_ready", "Service Unavailable", "Database is not ready.")
			return
		}
		pkgapi.WriteJSON(w, http.StatusOK, statusResponse{Status: "ready"})
	})

	docsHandler.Register(r)

	v1 := chi.NewRouter()
	v1.Use(mw.JSONContentType)
	txnHandler.Register(v1)
	r.Mount("/v1", v1)

	corsHandler := api.CORS(cfg.CORSAllowOrigins, r)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           corsHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("HTTP server started", "address", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve HTTP: %w", err)
	case <-sigCtx.Done():
		logger.Info("shutting down HTTP server")
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
		if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	}
}

func runMigrations(db *gorm.DB) error {
	db.Migrator().DropTable(&database.Transaction{})
	db.Exec("DROP TYPE IF EXISTS transaction_type CASCADE")

	createTable := `
	CREATE TABLE "Transaction" (
		id TEXT PRIMARY KEY,
		type VARCHAR(50) NOT NULL,
		amount NUMERIC(15, 2) NOT NULL,
		category TEXT NOT NULL,
		description TEXT,
		date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)
	`
	if err := db.Exec(createTable).Error; err != nil {
		return err
	}

	db.Exec("CREATE INDEX idx_transaction_date ON \"Transaction\"(date)")

	return nil
}
