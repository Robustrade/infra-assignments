// PostgreSQL implementation of Repository, plus the migration runner that owns
// the schema. Migrations are embedded in the binary and applied at startup, so a
// deployment needs no separate migration object; the schema_migrations ledger
// makes that safe to repeat and safe to run from several replicas at once,
// because the primary key insert serialises the winner. NewPostgres retries the
// initial connection for a bounded window so the app tolerates Postgres becoming
// ready after it does, then fails fast and visibly if it never does.
//
// The driver is lib/pq rather than pgx because CI pins Go 1.22, and every pgx v5
// release that still builds on 1.22 transitively pins x/crypto and x/text at
// versions carrying unpatched HIGH advisories. lib/pq has no dependencies at
// all, so the module graph — and therefore the vulnerability surface — is
// exactly one package. Both drivers speak database/sql, so this is a one-line
// swap once the toolchain moves to 1.23 or later.

package repository

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"time"

	_ "github.com/lib/pq"

	"config-service/internal/domain"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const (
	connectRetryInterval = 2 * time.Second
	connectRetryTimeout  = 30 * time.Second

	maxOpenConns    = 10
	maxIdleConns    = 5
	connMaxLifetime = 30 * time.Minute
)

const (
	selectConfigByID = `SELECT id, host, port, app_name, log_level FROM configs WHERE id = $1`

	upsertConfigRecord = `
INSERT INTO configs (id, host, port, app_name, log_level)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET
    host = EXCLUDED.host,
    port = EXCLUDED.port,
    app_name = EXCLUDED.app_name,
    log_level = EXCLUDED.log_level,
    updated_at = now()`

	createMigrationLedger = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version    TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`

	claimMigrationVersion = `INSERT INTO schema_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING`
)

type Postgres struct {
	db *sql.DB
}

func NewPostgres(ctx context.Context, url string) (*Postgres, error) {
	db, err := sql.Open("postgres", url)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(connMaxLifetime)

	if err := waitForDatabase(ctx, db); err != nil {
		_ = db.Close()

		return nil, err
	}

	return &Postgres{db: db}, nil
}

func waitForDatabase(ctx context.Context, db *sql.DB) error {
	deadline := time.Now().Add(connectRetryTimeout)

	for {
		attemptCtx, cancel := context.WithTimeout(ctx, connectRetryInterval)
		err := db.PingContext(attemptCtx)
		cancel()

		if err == nil {
			return nil
		}

		if time.Now().After(deadline) {
			return fmt.Errorf("database unreachable after %s: %w", connectRetryTimeout, err)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(connectRetryInterval):
		}
	}
}

func (r *Postgres) Migrate(ctx context.Context) error {
	if _, err := r.db.ExecContext(ctx, createMigrationLedger); err != nil {
		return fmt.Errorf("create migration ledger: %w", err)
	}

	names, err := fs.Glob(migrationFiles, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}

	sort.Strings(names)

	for _, name := range names {
		if err := r.applyMigration(ctx, name); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
	}

	return nil
}

func (r *Postgres) applyMigration(ctx context.Context, name string) error {
	statements, err := migrationFiles.ReadFile(name)
	if err != nil {
		return err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback() }()

	claimed, err := tx.ExecContext(ctx, claimMigrationVersion, path.Base(name))
	if err != nil {
		return err
	}

	applied, err := claimed.RowsAffected()
	if err != nil {
		return err
	}

	if applied == 0 {
		return nil
	}

	if _, err := tx.ExecContext(ctx, string(statements)); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Postgres) Get(ctx context.Context, id string) (*domain.Config, error) {
	var cfg domain.Config

	row := r.db.QueryRowContext(ctx, selectConfigByID, id)

	err := row.Scan(&cfg.ID, &cfg.Host, &cfg.Port, &cfg.AppName, &cfg.LogLevel)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("select config: %w", err)
	}

	return &cfg, nil
}

func (r *Postgres) Upsert(ctx context.Context, cfg *domain.Config) error {
	_, err := r.db.ExecContext(ctx, upsertConfigRecord, cfg.ID, cfg.Host, cfg.Port, cfg.AppName, cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("upsert config: %w", err)
	}

	return nil
}

func (r *Postgres) Ping(ctx context.Context) error {
	return r.db.PingContext(ctx)
}

func (r *Postgres) Close() error {
	return r.db.Close()
}
