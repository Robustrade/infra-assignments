// Process entrypoint and the only wiring layer: it loads configuration, builds
// the logger, chooses a storage implementation, assembles the HTTP server and
// manages the lifecycle. Storage selection happens exactly once here — a set
// DATABASE_URL means Postgres with migrations applied before the server accepts
// traffic, and an unset one means in-memory with a warning, which keeps a bare
// `docker run` useful. Shutdown is graceful because Kubernetes rollouts send
// SIGTERM and in-flight requests should finish rather than be severed.

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"config-service/internal/config"
	"config-service/internal/handler"
	"config-service/internal/logging"
	"config-service/internal/repository"
	"config-service/internal/service"
)

const (
	readTimeout     = 10 * time.Second
	writeTimeout    = 10 * time.Second
	idleTimeout     = 60 * time.Second
	shutdownTimeout = 10 * time.Second
)

func main() {
	if err := run(); err != nil {
		slog.Error("service stopped with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logging.New(cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	repo, err := newRepository(ctx, cfg, log)
	if err != nil {
		return err
	}

	defer closeRepository(repo, log)

	h := handler.New(service.New(repo), log)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      h.WithLogging(mux),
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Info("server starting",
			slog.Int("port", cfg.Port),
			slog.String("log_level", cfg.LogLevel),
		)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	select {
	case err := <-serverErrors:
		return fmt.Errorf("listen and serve: %w", err)
	case <-ctx.Done():
		log.Info("shutdown signal received", slog.Duration("drain_timeout", shutdownTimeout))
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	log.Info("shutdown complete")

	return nil
}

func newRepository(ctx context.Context, cfg *config.App, log *slog.Logger) (repository.Repository, error) {
	if cfg.DatabaseURL == "" {
		log.Warn("DATABASE_URL is not set, falling back to in-memory storage; records are lost on restart")

		return repository.NewMemory(), nil
	}

	postgres, err := repository.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	if err := postgres.Migrate(ctx); err != nil {
		_ = postgres.Close()

		return nil, fmt.Errorf("run migrations: %w", err)
	}

	log.Info("storage ready", slog.String("mode", "postgres"))

	return postgres, nil
}

func closeRepository(repo repository.Repository, log *slog.Logger) {
	closer, ok := repo.(io.Closer)
	if !ok {
		return
	}

	if err := closer.Close(); err != nil {
		log.Error("close storage failed", slog.String("error", err.Error()))
	}
}
