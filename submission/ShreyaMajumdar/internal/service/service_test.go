package service_test

import (
	"context"
	"errors"
	"testing"

	"config-service/internal/domain"
	"config-service/internal/repository"
	"config-service/internal/service"
)

func TestUpsertAndGet(t *testing.T) {
	svc := service.New(repository.NewInMemory())
	ctx := context.Background()

	cfg := &domain.Config{ID: "cfg_1", Host: "h", Port: 80, AppName: "app", LogLevel: "INFO"}
	if err := svc.UpsertConfig(ctx, cfg); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	got, err := svc.GetConfig(ctx, "cfg_1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.AppName != "app" {
		t.Fatalf("expected app, got %q", got.AppName)
	}
}

func TestGetMissingReturnsNotFound(t *testing.T) {
	svc := service.New(repository.NewInMemory())

	_, err := svc.GetConfig(context.Background(), "nope")
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestUpsertRejectsInvalidConfig(t *testing.T) {
	svc := service.New(repository.NewInMemory())

	err := svc.UpsertConfig(context.Background(), &domain.Config{ID: "cfg_1"})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected a validation error, got %v", err)
	}
}

// Stored records must not be reachable through a caller-held pointer.
func TestStoredRecordIsIsolated(t *testing.T) {
	repo := repository.NewInMemory()
	ctx := context.Background()

	cfg := &domain.Config{ID: "cfg_1", Host: "original", Port: 80, AppName: "app", LogLevel: "INFO"}
	if err := repo.Upsert(ctx, cfg); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	cfg.Host = "mutated-by-caller"

	got, err := repo.Get(ctx, "cfg_1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.Host != "original" {
		t.Fatalf("stored record was mutated through the caller's pointer: %q", got.Host)
	}
}

func TestHealthOnInMemoryRepo(t *testing.T) {
	svc := service.New(repository.NewInMemory())

	if err := svc.Health(context.Background()); err != nil {
		t.Fatalf("expected in-memory repo to be healthy, got %v", err)
	}
}
