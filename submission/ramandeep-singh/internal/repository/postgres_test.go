package repository_test

// Integration tests for the PostgreSQL repository.
// These tests require a real PostgreSQL instance and are skipped unless
// the POSTGRES_TEST_DSN environment variable is set.
//
// Run integration tests with:
//
//	POSTGRES_TEST_DSN="host=localhost port=5432 user=configuser password=changeme dbname=configdb sslmode=disable" \
//	  go test ./internal/repository/... -run TestPostgres -v
//
// In local development, use the Kind-deployed postgres with port-forward:
//
//	kubectl -n config-service port-forward svc/postgres 5432:5432 &
import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/ramandeep-singh/config-service/internal/domain"
	"github.com/ramandeep-singh/config-service/internal/repository"
)

func skipIfNoPostgres(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_DSN not set — skipping PostgreSQL integration tests")
	}
	return dsn
}

func TestPostgresUpsertAndGet(t *testing.T) {
	dsn := skipIfNoPostgres(t)

	db, err := repository.OpenDB(dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}

	// Ensure the table exists (for standalone test runs after migration).
	_, _ = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS configs (
			id TEXT PRIMARY KEY,
			host TEXT NOT NULL,
			port INTEGER NOT NULL,
			app_name TEXT NOT NULL,
			log_level TEXT NOT NULL DEFAULT 'INFO',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`)

	repo := repository.NewPostgres(db)

	id := "test_pg_" + t.Name()

	// Clean up before and after.
	_, _ = db.ExecContext(ctx, "DELETE FROM configs WHERE id = $1", id)
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM configs WHERE id = $1", id)
	})

	cfg := &domain.Config{
		ID:       id,
		Host:     "pg-host",
		Port:     5432,
		AppName:  "pg-test",
		LogLevel: "DEBUG",
	}

	// Insert.
	inserted, err := repo.Upsert(ctx, cfg)
	if err != nil {
		t.Fatalf("upsert insert: %v", err)
	}
	if !inserted {
		t.Fatal("expected inserted=true")
	}
	if cfg.CreatedAt.IsZero() {
		t.Fatal("created_at not set")
	}

	// Get.
	got, err := repo.Get(ctx, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Host != "pg-host" {
		t.Fatalf("host: want pg-host, got %s", got.Host)
	}

	// Update.
	cfg.Host = "updated-host"
	inserted, err = repo.Upsert(ctx, cfg)
	if err != nil {
		t.Fatalf("upsert update: %v", err)
	}
	if inserted {
		t.Fatal("expected inserted=false on update")
	}

	got, _ = repo.Get(ctx, id)
	if got.Host != "updated-host" {
		t.Fatalf("updated host: want updated-host, got %s", got.Host)
	}
}

func TestPostgresGetNotFound(t *testing.T) {
	dsn := skipIfNoPostgres(t)

	db, err := repository.OpenDB(dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	repo := repository.NewPostgres(db)
	_, err = repo.Get(context.Background(), "definitely-does-not-exist-xyz")
	if err != repository.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
