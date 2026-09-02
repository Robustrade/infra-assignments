package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/ramandeep-singh/config-service/internal/handler"
	"github.com/ramandeep-singh/config-service/internal/middleware"
	"github.com/ramandeep-singh/config-service/internal/repository"
	"github.com/ramandeep-singh/config-service/internal/service"
	"github.com/ramandeep-singh/config-service/migrations"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLogLevel(env("LOG_LEVEL", "INFO")),
	}))

	if err := run(logger); err != nil {
		logger.Error("fatal error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	port, err := parsePort(env("APP_PORT", "8080"))
	if err != nil {
		return fmt.Errorf("APP_PORT: %w", err)
	}

	dsn := buildDSN()
	logger.Info("starting config-service",
		"port", port,
		"db_host", env("DB_HOST", "localhost"),
		"db_name", env("DB_NAME", "configdb"),
	)

	// Open database connection.
	db, err := repository.OpenDB(dsn)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer db.Close()

	// Retry connecting until ready (handles pod start-up ordering).
	if err := waitForDB(db, logger, 30*time.Second); err != nil {
		return fmt.Errorf("db not ready: %w", err)
	}

	// Run migrations embedded in the binary.
	if err := runMigrations(db, logger); err != nil {
		return fmt.Errorf("migrations: %w", err)
	}

	repo := repository.NewPostgres(db)
	svc := service.New(repo)
	h := handler.New(svc, logger)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// Prometheus metrics endpoint.
	mux.Handle("GET /metrics", promhttp.Handler())

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      middleware.Observability(mux, logger),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown on SIGTERM / SIGINT.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		<-quit
		logger.Info("shutdown signal received")
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
		}
	}()

	logger.Info("http server listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("listen: %w", err)
	}
	logger.Info("server shut down cleanly")
	return nil
}

// waitForDB retries db.PingContext until the database is reachable or timeout expires.
func waitForDB(db *sql.DB, logger *slog.Logger, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	backoff := 500 * time.Millisecond
	for {
		if err := db.PingContext(ctx); err == nil {
			logger.Info("database connection established")
			return nil
		}
		logger.Warn("database not ready, retrying", "backoff_ms", backoff.Milliseconds())
		select {
		case <-ctx.Done():
			return fmt.Errorf("timed out waiting for database after %s", timeout)
		case <-time.After(backoff):
		}
		if backoff < 8*time.Second {
			backoff *= 2
		}
	}
}

// runMigrations applies embedded SQL migrations using golang-migrate.
func runMigrations(db *sql.DB, logger *slog.Logger) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("iofs: %w", err)
	}

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("migrate driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", src, "postgres", driver)
	if err != nil {
		return fmt.Errorf("migrate.NewWithInstance: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate.Up: %w", err)
	}

	logger.Info("migrations applied successfully")
	return nil
}

// --------------------------------------------------------------------------
// Config helpers
// --------------------------------------------------------------------------

func buildDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		env("DB_HOST", "localhost"),
		env("DB_PORT", "5432"),
		env("DB_USER", "configuser"),
		env("DB_PASSWORD", ""),
		env("DB_NAME", "configdb"),
	)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parsePort(s string) (int, error) {
	p, err := strconv.Atoi(s)
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("must be an integer between 1 and 65535, got %q", s)
	}
	return p, nil
}

func parseLogLevel(s string) slog.Level {
	switch s {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
