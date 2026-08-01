package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/k8s-config-service/internal/handler"
	"github.com/example/k8s-config-service/internal/repository"
	"github.com/example/k8s-config-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

func main() {
	// ── Logger ──────────────────────────────────────────────────────────────
	logger, _ := zap.NewProduction()
	defer logger.Sync() //nolint:errcheck

	// ── Config from environment ─────────────────────────────────────────────
	dbURL := mustEnv("DATABASE_URL", logger)
	port   := envOr("PORT", "8080")

	logger.Info("starting config-service",
		zap.String("port", port),
	)

	// ── Database pool ───────────────────────────────────────────────────────
	pool, err := connectWithRetry(dbURL, logger)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	// ── Migrations ──────────────────────────────────────────────────────────
	if err := runMigrations(dbURL, logger); err != nil {
		logger.Fatal("migration failed", zap.Error(err))
	}

	// ── Wire dependencies ───────────────────────────────────────────────────
	repo    := repository.NewPostgresConfigRepository(pool)
	svc     := service.NewConfigService(repo, logger)
	cfgH    := handler.NewConfigHandler(svc, logger)
	healthH := handler.NewHealthHandler(pool)

	// ── Router ──────────────────────────────────────────────────────────────
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(requestLogger(logger))

	r.GET("/ping",          healthH.Ping)
	r.GET("/ready",         healthH.Ready)
	r.GET("/metrics",       gin.WrapH(promhttp.Handler()))
	r.GET("/configs/:id",   cfgH.GetConfig)
	r.POST("/configs",      cfgH.UpsertConfig)

	// ── HTTP server with graceful shutdown ──────────────────────────────────
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		logger.Info("server listening", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", zap.Error(err))
	}
	logger.Info("server stopped")
}

// connectWithRetry tries to establish a DB pool, retrying up to 10 times.
// This handles the race between the app pod and the DB pod on startup.
func connectWithRetry(dsn string, logger *zap.Logger) (*pgxpool.Pool, error) {
	var pool *pgxpool.Pool
	var err error
	for i := 1; i <= 10; i++ {
		pool, err = pgxpool.New(context.Background(), dsn)
		if err == nil {
			if pingErr := pool.Ping(context.Background()); pingErr == nil {
				logger.Info("database connected", zap.Int("attempt", i))
				return pool, nil
			}
			pool.Close()
		}
		logger.Warn("database not ready, retrying...",
			zap.Int("attempt", i), zap.Error(err))
		time.Sleep(time.Duration(i) * 2 * time.Second)
	}
	return nil, fmt.Errorf("could not connect to database after retries: %w", err)
}

func runMigrations(dsn string, logger *zap.Logger) error {
	m, err := migrate.New("file://migrations", dsn)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	logger.Info("migrations applied")
	return nil
}

func requestLogger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
		)
	}
}

func mustEnv(key string, logger *zap.Logger) string {
	v := os.Getenv(key)
	if v == "" {
		logger.Fatal("required environment variable not set", zap.String("key", key))
	}
	return v
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
