package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"config-service/internal/domain"
)

// Repository is the persistence contract for configs. Defined as an
// interface so the service layer never depends on the concrete Postgres
// implementation directly.
type Repository interface {
	Get(ctx context.Context, id string) (*domain.Config, error)
	Upsert(ctx context.Context, cfg *domain.Config) (created bool, err error)
	Ping(ctx context.Context) error
}

type postgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository wraps an existing connection pool. The pool's
// lifecycle (creation, retry-on-startup, closing) is owned by the caller.
func NewPostgresRepository(pool *pgxpool.Pool) Repository {
	return &postgresRepository{pool: pool}
}

func (r *postgresRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *postgresRepository) Get(ctx context.Context, id string) (*domain.Config, error) {
	const query = `
		SELECT id, host, port, app_name, log_level, created_at, updated_at
		FROM configs
		WHERE id = $1`

	var cfg domain.Config
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&cfg.ID, &cfg.Host, &cfg.Port, &cfg.AppName, &cfg.LogLevel,
		&cfg.CreatedAt, &cfg.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("query config %q: %w", id, err)
	}

	return &cfg, nil
}

// Upsert inserts a new config or fully replaces an existing one with the
// same id. Returns created=true when a new row was inserted.
func (r *postgresRepository) Upsert(ctx context.Context, cfg *domain.Config) (bool, error) {
	const query = `
		INSERT INTO configs (id, host, port, app_name, log_level, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, now(), now())
		ON CONFLICT (id) DO UPDATE SET
			host = EXCLUDED.host,
			port = EXCLUDED.port,
			app_name = EXCLUDED.app_name,
			log_level = EXCLUDED.log_level,
			updated_at = now()
		RETURNING (xmax = 0) AS inserted, created_at, updated_at`

	var created bool
	err := r.pool.QueryRow(ctx, query,
		cfg.ID, cfg.Host, cfg.Port, cfg.AppName, cfg.LogLevel,
	).Scan(&created, &cfg.CreatedAt, &cfg.UpdatedAt)
	if err != nil {
		return false, fmt.Errorf("upsert config %q: %w", cfg.ID, err)
	}

	return created, nil
}
