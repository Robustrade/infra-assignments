package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	// Registers the "postgres" driver with database/sql.
	_ "github.com/lib/pq"

	"config-service/internal/domain"
)

const (
	maxOpenConns    = 10
	maxIdleConns    = 5
	connMaxLifetime = 30 * time.Minute
)

// Postgres is a Repository backed by PostgreSQL.
type Postgres struct {
	db *sql.DB
}

// NewPostgres opens a connection pool for the given DSN.
//
// sql.Open does not dial, so the service starts even when the database is
// still coming up. Readiness (not liveness) reflects reachability, which
// keeps a database outage from crash-looping the pod.
func NewPostgres(dsn string) (*Postgres, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(connMaxLifetime)

	return &Postgres{db: db}, nil
}

// Get retrieves a Config by its ID. Returns ErrNotFound when absent.
func (p *Postgres) Get(ctx context.Context, id string) (*domain.Config, error) {
	const query = `
		SELECT id, host, port, app_name, log_level
		FROM configs
		WHERE id = $1`

	var cfg domain.Config

	err := p.db.QueryRowContext(ctx, query, id).
		Scan(&cfg.ID, &cfg.Host, &cfg.Port, &cfg.AppName, &cfg.LogLevel)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrNotFound
	case err != nil:
		return nil, fmt.Errorf("get config %q: %w", id, err)
	}

	return &cfg, nil
}

// Upsert creates or updates a Config record, keyed on id.
func (p *Postgres) Upsert(ctx context.Context, cfg *domain.Config) error {
	const query = `
		INSERT INTO configs (id, host, port, app_name, log_level)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			host       = EXCLUDED.host,
			port       = EXCLUDED.port,
			app_name   = EXCLUDED.app_name,
			log_level  = EXCLUDED.log_level,
			updated_at = now()`

	if _, err := p.db.ExecContext(ctx, query,
		cfg.ID, cfg.Host, cfg.Port, cfg.AppName, cfg.LogLevel); err != nil {
		return fmt.Errorf("upsert config %q: %w", cfg.ID, err)
	}

	return nil
}

// Ping verifies the database is reachable. Used by the readiness probe.
func (p *Postgres) Ping(ctx context.Context) error {
	if err := p.db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}

	return nil
}

// Close releases the connection pool.
func (p *Postgres) Close() error {
	return p.db.Close()
}
