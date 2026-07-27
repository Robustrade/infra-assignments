package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"config-service/internal/domain"
)

// Postgres is a Repository backed by PostgreSQL using a pgx connection pool.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres builds a connection pool from a DSN and verifies connectivity.
//
// It retries the initial connection for up to connectTimeout so the service
// can start slightly ahead of, or during a brief blip of, the database — a
// common situation during a fresh local bring-up.
func NewPostgres(ctx context.Context, dsn string, connectTimeout time.Duration) (*Postgres, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	deadline := time.Now().Add(connectTimeout)
	for {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err = pool.Ping(pingCtx)
		cancel()
		if err == nil {
			return &Postgres{pool: pool}, nil
		}
		if time.Now().After(deadline) {
			pool.Close()
			return nil, fmt.Errorf("database not reachable within %s: %w", connectTimeout, err)
		}
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// Pool exposes the underlying pool so callers (e.g. the migrate command) can
// reuse the same connection settings.
func (p *Postgres) Pool() *pgxpool.Pool { return p.pool }

// Close releases all pooled connections.
func (p *Postgres) Close() { p.pool.Close() }

// Ping reports whether the database is currently reachable (readiness).
func (p *Postgres) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }

// Get retrieves a Config by ID, returning ErrNotFound when absent.
func (p *Postgres) Get(ctx context.Context, id string) (*domain.Config, error) {
	const q = `SELECT id, host, port, app_name, log_level FROM configs WHERE id = $1`

	var cfg domain.Config
	err := p.pool.QueryRow(ctx, q, id).
		Scan(&cfg.ID, &cfg.Host, &cfg.Port, &cfg.AppName, &cfg.LogLevel)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query config %q: %w", id, err)
	}
	return &cfg, nil
}

// Upsert creates or updates a Config record. It is idempotent on the primary
// key and refreshes updated_at on every write.
func (p *Postgres) Upsert(ctx context.Context, cfg *domain.Config) error {
	const q = `
		INSERT INTO configs (id, host, port, app_name, log_level)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			host       = EXCLUDED.host,
			port       = EXCLUDED.port,
			app_name   = EXCLUDED.app_name,
			log_level  = EXCLUDED.log_level,
			updated_at = now()`

	if _, err := p.pool.Exec(ctx, q, cfg.ID, cfg.Host, cfg.Port, cfg.AppName, cfg.LogLevel); err != nil {
		return fmt.Errorf("upsert config %q: %w", cfg.ID, err)
	}
	return nil
}
