package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/example/k8s-config-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ConfigRepository defines persistence operations for Config records.
type ConfigRepository interface {
	GetByID(ctx context.Context, id string) (*domain.Config, error)
	Upsert(ctx context.Context, req *domain.UpsertConfigRequest) (*domain.Config, error)
}

type postgresConfigRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresConfigRepository creates a repository backed by pgxpool.
func NewPostgresConfigRepository(pool *pgxpool.Pool) ConfigRepository {
	return &postgresConfigRepository{pool: pool}
}

func (r *postgresConfigRepository) GetByID(ctx context.Context, id string) (*domain.Config, error) {
	const q = `
		SELECT id, host, port, app_name, log_level, created_at, updated_at
		FROM configs
		WHERE id = $1`

	row := r.pool.QueryRow(ctx, q, id)
	cfg := &domain.Config{}
	err := row.Scan(
		&cfg.ID, &cfg.Host, &cfg.Port, &cfg.AppName,
		&cfg.LogLevel, &cfg.CreatedAt, &cfg.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrConfigNotFound
		}
		return nil, fmt.Errorf("repository: get config %q: %w", id, err)
	}
	return cfg, nil
}

func (r *postgresConfigRepository) Upsert(ctx context.Context, req *domain.UpsertConfigRequest) (*domain.Config, error) {
	const q = `
		INSERT INTO configs (id, host, port, app_name, log_level)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE
		  SET host      = EXCLUDED.host,
		      port      = EXCLUDED.port,
		      app_name  = EXCLUDED.app_name,
		      log_level = EXCLUDED.log_level,
		      updated_at = now()
		RETURNING id, host, port, app_name, log_level, created_at, updated_at`

	row := r.pool.QueryRow(ctx, q,
		req.ID, req.Host, req.Port, req.AppName, req.LogLevel,
	)
	cfg := &domain.Config{}
	err := row.Scan(
		&cfg.ID, &cfg.Host, &cfg.Port, &cfg.AppName,
		&cfg.LogLevel, &cfg.CreatedAt, &cfg.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("repository: upsert config %q: %w", req.ID, err)
	}
	return cfg, nil
}
