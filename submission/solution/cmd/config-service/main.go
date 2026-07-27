package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"config-service/internal/handler"
	"config-service/internal/observability"
	"config-service/internal/repository"
	"config-service/internal/service"
)

// version is overridable at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	logger := observability.NewLogger(getenv("LOG_LEVEL", "INFO"))

	switch cmd {
	case "serve":
		if err := runServe(logger); err != nil {
			logger.Error("server exited with error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	case "migrate":
		if err := runMigrate(logger); err != nil {
			logger.Error("migration failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	default:
		logger.Error("unknown command", slog.String("command", cmd))
		fmt.Fprintln(os.Stderr, "usage: config-service [serve|migrate]")
		os.Exit(2)
	}
}

// runServe wires dependencies and runs the HTTP server until it receives
// SIGINT/SIGTERM, then shuts down gracefully.
func runServe(logger *slog.Logger) error {
	port, err := parsePort(getenv("APP_PORT", "8080"))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	repo, cleanup, err := buildRepository(ctx, logger)
	if err != nil {
		return err
	}
	defer cleanup()

	metrics := observability.NewMetrics("config-service", version)
	svc := service.New(repo)
	h := handler.New(svc, logger, metrics)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           mux,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("config-service starting",
			slog.Int("port", port), slog.String("version", version))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		logger.Info("shutdown signal received, draining connections")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		logger.Info("shutdown complete")
		return nil
	}
}

// runMigrate connects to the database and applies pending migrations. It is
// intended to run as an init container / Job before the server starts.
func runMigrate(logger *slog.Logger) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required for migrate")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pg, err := repository.NewPostgres(ctx, dsn, 45*time.Second)
	if err != nil {
		return err
	}
	defer pg.Close()

	applied, err := repository.Migrate(ctx, pg.Pool())
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		logger.Info("database schema already up to date")
	} else {
		logger.Info("migrations applied", slog.Any("versions", applied))
	}
	return nil
}

// buildRepository selects the Postgres repository when DATABASE_URL is set,
// otherwise falls back to the in-memory store (useful for `go run` and tests).
func buildRepository(ctx context.Context, logger *slog.Logger) (repository.Repository, func(), error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		logger.Warn("DATABASE_URL not set — using non-persistent in-memory store")
		return repository.NewInMemory(), func() {}, nil
	}

	logger.Info("connecting to PostgreSQL")
	pg, err := repository.NewPostgres(ctx, dsn, 30*time.Second)
	if err != nil {
		return nil, nil, err
	}
	logger.Info("connected to PostgreSQL")
	return pg, pg.Close, nil
}

func parsePort(s string) (int, error) {
	port, err := strconv.Atoi(s)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("APP_PORT must be an integer between 1 and 65535, got %q", s)
	}
	return port, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
