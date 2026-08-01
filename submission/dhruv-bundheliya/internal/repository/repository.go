package repository

import (
	"context"
	"errors"

	"config-service/internal/domain"
)

// ErrNotFound is returned when a config record does not exist.
var ErrNotFound = errors.New("config not found")

// Repository defines storage operations for Config records. Handlers and
// the service layer depend only on this interface, so the backing store
// (Postgres in production, an in-memory fake in tests) is swappable.
type Repository interface {
	Get(ctx context.Context, id string) (*domain.Config, error)
	Upsert(ctx context.Context, cfg *domain.Config) error
	Ping(ctx context.Context) error
}
