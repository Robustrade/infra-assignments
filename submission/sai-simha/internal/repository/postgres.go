package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"config-service/internal/domain"

	_ "github.com/lib/pq"
)

type Postgres struct {
	db *sql.DB
}

func NewPostgres(dsn string) (*Postgres, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.PingContext(context.Background()); err != nil {
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	return &Postgres{db: db}, nil
}

func (p *Postgres) Migrate(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS configs (
		id         TEXT PRIMARY KEY,
		host       TEXT NOT NULL,
		port       INTEGER NOT NULL CHECK (port > 0 AND port <= 65535),
		app_name   TEXT NOT NULL,
		log_level  TEXT NOT NULL DEFAULT 'INFO' CHECK (log_level IN ('TRACE','DEBUG','INFO','WARN','ERROR','FATAL')),
		created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
	);
	CREATE INDEX IF NOT EXISTS idx_configs_app_name ON configs (app_name);
	`
	_, err := p.db.ExecContext(ctx, query)
	return err
}

func (p *Postgres) Get(ctx context.Context, id string) (*domain.Config, error) {
	row := p.db.QueryRowContext(ctx,
		`SELECT id, host, port, app_name, log_level, created_at, updated_at
		 FROM configs WHERE id = $1`, id)

	var cfg domain.Config
	err := row.Scan(&cfg.ID, &cfg.Host, &cfg.Port, &cfg.AppName, &cfg.LogLevel, &cfg.CreatedAt, &cfg.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scanning config row: %w", err)
	}
	return &cfg, nil
}

func (p *Postgres) Upsert(ctx context.Context, cfg *domain.Config) (*domain.Config, error) {
	now := time.Now().UTC()
	row := p.db.QueryRowContext(ctx, `
		INSERT INTO configs (id, host, port, app_name, log_level, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		ON CONFLICT (id) DO UPDATE SET
			host       = EXCLUDED.host,
			port       = EXCLUDED.port,
			app_name   = EXCLUDED.app_name,
			log_level  = EXCLUDED.log_level,
			updated_at = $6
		RETURNING id, host, port, app_name, log_level, created_at, updated_at`,
		cfg.ID, cfg.Host, cfg.Port, cfg.AppName, cfg.LogLevel, now)

	var result domain.Config
	err := row.Scan(&result.ID, &result.Host, &result.Port, &result.AppName, &result.LogLevel,
		&result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("upserting config: %w", err)
	}
	return &result, nil
}

func (p *Postgres) Ping(ctx context.Context) error {
	return p.db.PingContext(ctx)
}

func (p *Postgres) Close() error {
	return p.db.Close()
}
