package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // pgx driver

	"github.com/ramandeep-singh/config-service/internal/domain"
	"github.com/ramandeep-singh/config-service/internal/metrics"
)

// Postgres is a PostgreSQL-backed Repository implementation.
type Postgres struct {
	db *sql.DB
}

// NewPostgres returns a new Postgres repository backed by the given *sql.DB.
// The caller is responsible for closing db.
func NewPostgres(db *sql.DB) *Postgres {
	return &Postgres{db: db}
}

// Ping checks database connectivity.
func (r *Postgres) Ping(ctx context.Context) error {
	start := time.Now()
	err := r.db.PingContext(ctx)
	metrics.DBOperationDuration.WithLabelValues("ping").Observe(time.Since(start).Seconds())
	if err != nil {
		metrics.DBOperationsTotal.WithLabelValues("ping", "error").Inc()
		return err
	}
	metrics.DBOperationsTotal.WithLabelValues("ping", "success").Inc()
	return nil
}

// Get retrieves a Config by its ID.
// Returns ErrNotFound if no row exists.
func (r *Postgres) Get(ctx context.Context, id string) (*domain.Config, error) {
	start := time.Now()
	defer func() {
		metrics.DBOperationDuration.WithLabelValues("get").Observe(time.Since(start).Seconds())
	}()

	const q = `
		SELECT id, host, port, app_name, log_level, created_at, updated_at
		FROM   configs
		WHERE  id = $1`

	var cfg domain.Config
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&cfg.ID, &cfg.Host, &cfg.Port,
		&cfg.AppName, &cfg.LogLevel,
		&cfg.CreatedAt, &cfg.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		metrics.DBOperationsTotal.WithLabelValues("get", "not_found").Inc()
		return nil, ErrNotFound
	}
	if err != nil {
		metrics.DBOperationsTotal.WithLabelValues("get", "error").Inc()
		return nil, fmt.Errorf("postgres.Get: %w", err)
	}
	metrics.DBOperationsTotal.WithLabelValues("get", "success").Inc()
	return &cfg, nil
}

// Upsert creates or updates a Config record using PostgreSQL's
// INSERT … ON CONFLICT (id) DO UPDATE SET … pattern.
// It returns inserted=true when a new row was created.
func (r *Postgres) Upsert(ctx context.Context, cfg *domain.Config) (bool, error) {
	start := time.Now()
	defer func() {
		metrics.DBOperationDuration.WithLabelValues("upsert").Observe(time.Since(start).Seconds())
	}()

	const q = `
		INSERT INTO configs (id, host, port, app_name, log_level, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (id) DO UPDATE
			SET host       = EXCLUDED.host,
			    port       = EXCLUDED.port,
			    app_name   = EXCLUDED.app_name,
			    log_level  = EXCLUDED.log_level,
			    updated_at = NOW()
		RETURNING created_at, updated_at,
		          (xmax = 0) AS inserted`

	var inserted bool
	err := r.db.QueryRowContext(ctx, q,
		cfg.ID, cfg.Host, cfg.Port, cfg.AppName, cfg.LogLevel,
	).Scan(&cfg.CreatedAt, &cfg.UpdatedAt, &inserted)
	if err != nil {
		metrics.DBOperationsTotal.WithLabelValues("upsert", "error").Inc()
		return false, fmt.Errorf("postgres.Upsert: %w", err)
	}
	metrics.DBOperationsTotal.WithLabelValues("upsert", "success").Inc()
	return inserted, nil
}

// OpenDB opens a PostgreSQL database connection and configures the pool.
func OpenDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(1 * time.Minute)

	return db, nil
}
