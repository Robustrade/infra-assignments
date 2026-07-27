package repository

import (
	"context"
	"errors"

	"config-service/internal/domain"
)

// ErrNotFound is returned when a config record does not exist.
var ErrNotFound = errors.New("config not found")

// Repository defines storage operations for Config records. Handlers and the
// service layer depend only on this interface, so the backing store
// (in-memory, PostgreSQL, …) can change without touching business logic.
type Repository interface {
	Get(ctx context.Context, id string) (*domain.Config, error)
	Upsert(ctx context.Context, cfg *domain.Config) error
}

// Pinger is implemented by repositories that talk to an external datastore and
// can report whether that datastore is currently reachable. Readiness checks
// use this to distinguish "process is up" (liveness) from "dependencies are
// healthy" (readiness). The in-memory repository intentionally does not
// implement it.
type Pinger interface {
	Ping(ctx context.Context) error
}
