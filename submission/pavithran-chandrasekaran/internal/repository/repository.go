package repository

import (
	"context"
	"database/sql"
	"errors"

	"config-service/internal/domain"

	_ "github.com/lib/pq"
)

// ErrNotFound is returned when a config record does not exist.
var ErrNotFound = errors.New("config not found")

// Repository defines storage operations.
type Repository interface {
	Get(ctx context.Context, id string) (*domain.Config, error)
	Upsert(ctx context.Context, cfg *domain.Config) error
}

// PostgresRepository implements Repository using PostgreSQL.
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository creates a PostgreSQL repository.
func NewPostgresRepository(db *sql.DB) Repository {
	return &PostgresRepository{
		db: db,
	}
}

// Get retrieves a configuration by ID.
func (r *PostgresRepository) Get(ctx context.Context, id string) (*domain.Config, error) {

	query := `
	SELECT id, host, port, app_name, log_level
	FROM config
	WHERE id = $1;
	`

	cfg := &domain.Config{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&cfg.ID,
		&cfg.Host,
		&cfg.Port,
		&cfg.AppName,
		&cfg.LogLevel,
	)

	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, err
	}

	return cfg, nil
}

// Upsert inserts or updates a configuration.
func (r *PostgresRepository) Upsert(ctx context.Context, cfg *domain.Config) error {

	query := `
	INSERT INTO config
	(id, host, port, app_name, log_level)
	VALUES
	($1,$2,$3,$4,$5)

	ON CONFLICT(id)
	DO UPDATE SET
		host = EXCLUDED.host,
		port = EXCLUDED.port,
		app_name = EXCLUDED.app_name,
		log_level = EXCLUDED.log_level;
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		cfg.ID,
		cfg.Host,
		cfg.Port,
		cfg.AppName,
		cfg.LogLevel,
	)

	return err
}
