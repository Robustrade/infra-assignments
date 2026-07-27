// Command config-service serves the configuration API.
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

	"config-service/internal/config"
	"config-service/internal/handler"
	"config-service/internal/httpx"
	"config-service/internal/metrics"
	"config-service/internal/repository"
	"config-service/internal/service"
)

const (
	readTimeout     = 10 * time.Second
	writeTimeout    = 10 * time.Second
	idleTimeout     = 60 * time.Second
	shutdownTimeout = 15 * time.Second
)

func main() {
	if err := run(); err != nil {
		slog.Error("service stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := newLogger(cfg.LogLevel)
	slog.SetDefault(log)

	repo, closeRepo, err := newRepository(cfg, log)
	if err != nil {
		return err
	}

	defer func() {
		if cerr := closeRepo(); cerr != nil {
			log.Error("closing repository", "error", cerr)
		}
	}()

	reg := metrics.New()
	svc := service.New(repo)
	h := handler.New(svc, reg, log)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      httpx.Observe(mux, reg, log),
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}

	// Cancelled on SIGINT/SIGTERM so Kubernetes can drain the pod cleanly.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)

	go func() {
		log.Info("config-service listening",
			"port", cfg.Port,
			"log_level", cfg.LogLevel,
			"storage", storageKind(cfg),
		)

		if serr := srv.ListenAndServe(); serr != nil && !errors.Is(serr, http.ErrServerClosed) {
			errCh <- serr
		}
	}()

	select {
	case serr := <-errCh:
		return serr
	case <-ctx.Done():
		log.Info("shutdown signal received, draining connections")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	log.Info("shutdown complete")

	return nil
}

// newRepository picks the backing store. Postgres is what the service is
// deployed with; the in-memory store exists so the binary can be run locally
// without a database, and it is loudly logged so it is never mistaken for the
// real thing.
func newRepository(cfg config.Config, log *slog.Logger) (repository.Repository, func() error, error) {
	if !cfg.UsesDatabase() {
		log.Warn("DATABASE_URL is not set, falling back to in-memory storage (data will not persist)")

		return repository.NewInMemory(), func() error { return nil }, nil
	}

	pg, err := repository.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		return nil, nil, err
	}

	return pg, pg.Close, nil
}

func storageKind(cfg config.Config) string {
	if cfg.UsesDatabase() {
		return "postgres"
	}

	return "in-memory"
}

func newLogger(level string) *slog.Logger {
	var lvl slog.Level

	switch level {
	case "DEBUG":
		lvl = slog.LevelDebug
	case "WARN":
		lvl = slog.LevelWarn
	case "ERROR":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}
