//go:build integration

// Package repository integration tests exercise the real PostgreSQL backend.
//
// They are gated behind the `integration` build tag so the default
// `go test ./...` (used in CI) does not require a database. Run them against a
// live database with:
//
//	DATABASE_URL=postgres://config:config@localhost:5432/config?sslmode=disable \
//	  go test -tags=integration ./internal/repository/...
package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"config-service/internal/domain"
)

func TestPostgresRoundTrip(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set; skipping integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pg, err := NewPostgres(ctx, dsn, 10*time.Second)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pg.Close()

	if _, err := Migrate(ctx, pg.Pool()); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	want := &domain.Config{ID: "it_cfg", Host: "h", Port: 5432, AppName: "it", LogLevel: "INFO"}
	if err := pg.Upsert(ctx, want); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	// Update path of the upsert.
	want.Host = "h2"
	if err := pg.Upsert(ctx, want); err != nil {
		t.Fatalf("upsert update: %v", err)
	}

	got, err := pg.Get(ctx, want.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Host != "h2" {
		t.Fatalf("expected updated host h2, got %q", got.Host)
	}

	if _, err := pg.Get(ctx, "missing"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
