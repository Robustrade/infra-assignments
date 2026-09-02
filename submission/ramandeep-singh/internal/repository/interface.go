package repository

import (
	"context"
	"errors"

	"github.com/ramandeep-singh/config-service/internal/domain"
)

// ErrNotFound is returned when a config record does not exist.
var ErrNotFound = errors.New("config not found")

// Repository defines storage operations for Config records.
// Both the PostgreSQL and in-memory implementations satisfy this interface.
type Repository interface {
	// Get retrieves a Config by its ID. Returns ErrNotFound when absent.
	Get(ctx context.Context, id string) (*domain.Config, error)

	// Upsert creates or replaces a Config record.
	// Returns (true, nil) on insert, (false, nil) on update.
	Upsert(ctx context.Context, cfg *domain.Config) (inserted bool, err error)

	// Ping checks database connectivity. Used by the readiness probe.
	Ping(ctx context.Context) error
}
