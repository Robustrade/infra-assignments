package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"config-service/internal/domain"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Postgres is a Repository implementation backed by PostgreSQL.
type Postgres struct {
	db *sql.DB
}

// NewPostgres opens a connection pool against dsn. It does not verify
// connectivity; callers should use Ping (directly or via the /readyz
// handler) to confirm the database is reachable.
func NewPostgres(dsn string) (*Postgres, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres connection: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	return &Postgres{db: db}, nil
}

// Close releases the underlying connection pool.
func (p *Postgres) Close() error {
	return p.db.Close()
}

// Ping verifies the database is reachable, used by the readiness probe.
func (p *Postgres) Ping(ctx context.Context) error {
	return p.db.PingContext(ctx)
}

// Get retrieves a Config by its ID. Returns ErrNotFound when absent.
func (p *Postgres) Get(ctx context.Context, id string) (*domain.Config, error) {
	const q = `
		SELECT id, host, port, app_name, log_level, created_at, updated_at
		FROM configs
		WHERE id = $1`

	var cfg domain.Config
	err := p.db.QueryRowContext(ctx, q, id).Scan(
		&cfg.ID, &cfg.Host, &cfg.Port, &cfg.AppName, &cfg.LogLevel,
		&cfg.CreatedAt, &cfg.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query config %q: %w", id, err)
	}

	return &cfg, nil
}

// Upsert creates a Config record or updates it in place when the ID
// already exists. updated_at is refreshed on every write; created_at is
// only set on insert.
func (p *Postgres) Upsert(ctx context.Context, cfg *domain.Config) error {
	const q = `
		INSERT INTO configs (id, host, port, app_name, log_level)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE
		SET host = EXCLUDED.host,
		    port = EXCLUDED.port,
		    app_name = EXCLUDED.app_name,
		    log_level = EXCLUDED.log_level,
		    updated_at = now()
		RETURNING created_at, updated_at`

	err := p.db.QueryRowContext(ctx, q, cfg.ID, cfg.Host, cfg.Port, cfg.AppName, cfg.LogLevel).
		Scan(&cfg.CreatedAt, &cfg.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert config %q: %w", cfg.ID, err)
	}

	return nil
}
