package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"config-service/internal/model"
)

// ErrNotFound is returned when a lookup finds no matching row.
// The service/handler layers translate this into a 404, keeping
// HTTP concerns out of the repository.
var ErrNotFound = errors.New("config not found")

// ConfigRepository is the persistence boundary. Nothing above this
// layer should know it's talking to Postgres specifically — that
// keeps the option open to swap storage later without touching
// handlers or business logic.
type ConfigRepository struct {
	db *sql.DB
}

func NewConfigRepository(db *sql.DB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

// Ping verifies live connectivity to the database. Used by the
// readiness probe — see handler/health.go for why this is split
// from the liveness check.
func (r *ConfigRepository) Ping(ctx context.Context) error {
	return r.db.PingContext(ctx)
}

// GetByID fetches a single config record.
func (r *ConfigRepository) GetByID(ctx context.Context, id string) (*model.Config, error) {
	const q = `
		SELECT id, host, port, app_name, log_level, created_at, updated_at
		FROM configs
		WHERE id = $1`

	var c model.Config
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&c.ID, &c.Host, &c.Port, &c.AppName, &c.LogLevel, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query config %s: %w", id, err)
	}
	return &c, nil
}

// Upsert creates the record if it doesn't exist, or updates it in
// place if it does. This is a single atomic statement (INSERT ...
// ON CONFLICT) rather than a read-then-write, which avoids a race
// between concurrent upserts of the same id.
func (r *ConfigRepository) Upsert(ctx context.Context, c *model.Config) (*model.Config, error) {
	const q = `
		INSERT INTO configs (id, host, port, app_name, log_level, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, now(), now())
		ON CONFLICT (id) DO UPDATE SET
			host = EXCLUDED.host,
			port = EXCLUDED.port,
			app_name = EXCLUDED.app_name,
			log_level = EXCLUDED.log_level,
			updated_at = now()
		RETURNING id, host, port, app_name, log_level, created_at, updated_at`

	var out model.Config
	err := r.db.QueryRowContext(ctx, q, c.ID, c.Host, c.Port, c.AppName, c.LogLevel).Scan(
		&out.ID, &out.Host, &out.Port, &out.AppName, &out.LogLevel, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert config %s: %w", c.ID, err)
	}
	return &out, nil
}
