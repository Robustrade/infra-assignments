package repository

import (
	"context"
	"errors"
	"sync"

	"config-service/internal/domain"
)

// ErrNotFound is returned when a config record does not exist.
var ErrNotFound = errors.New("config not found")

// Repository defines storage operations for Config records.
//
// Ping backs the readiness probe: it lets the HTTP layer report whether the
// store is actually reachable without knowing which implementation is in use.
type Repository interface {
	Get(ctx context.Context, id string) (*domain.Config, error)
	Upsert(ctx context.Context, cfg *domain.Config) error
	Ping(ctx context.Context) error
}

// InMemory is a thread-safe, in-memory Repository implementation.
// It is used for unit tests and as a stand-in when no database is configured.
type InMemory struct {
	mu   sync.RWMutex
	data map[string]domain.Config
}

// NewInMemory returns an initialised InMemory repository.
func NewInMemory() *InMemory {
	return &InMemory{data: make(map[string]domain.Config)}
}

// Get retrieves a Config by its ID. Returns ErrNotFound when absent.
func (r *InMemory) Get(_ context.Context, id string) (*domain.Config, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cfg, ok := r.data[id]
	if !ok {
		return nil, ErrNotFound
	}

	// Return a copy so callers cannot mutate stored state through the pointer.
	out := cfg

	return &out, nil
}

// Upsert creates or replaces a Config record.
func (r *InMemory) Upsert(_ context.Context, cfg *domain.Config) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[cfg.ID] = *cfg

	return nil
}

// Ping always succeeds: an in-process map has nothing to reach.
func (r *InMemory) Ping(_ context.Context) error {
	return nil
}
