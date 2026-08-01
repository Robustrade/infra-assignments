package repository

import (
	"context"
	"sync"
	"time"

	"config-service/internal/domain"
)

// InMemory is a thread-safe, in-memory Repository implementation. It exists
// for unit tests of the service and handler layers; production wiring
// always uses Postgres.
type InMemory struct {
	mu   sync.RWMutex
	data map[string]*domain.Config
}

// NewInMemory returns an initialised InMemory repository.
func NewInMemory() *InMemory {
	return &InMemory{data: make(map[string]*domain.Config)}
}

// Get retrieves a Config by its ID. Returns ErrNotFound when absent.
func (r *InMemory) Get(_ context.Context, id string) (*domain.Config, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cfg, ok := r.data[id]
	if !ok {
		return nil, ErrNotFound
	}

	cp := *cfg
	return &cp, nil
}

// Upsert creates or replaces a Config record.
func (r *InMemory) Upsert(_ context.Context, cfg *domain.Config) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	if existing, ok := r.data[cfg.ID]; ok {
		cfg.CreatedAt = existing.CreatedAt
	} else {
		cfg.CreatedAt = now
	}
	cfg.UpdatedAt = now

	cp := *cfg
	r.data[cfg.ID] = &cp

	return nil
}

// Ping always succeeds; there is no backing connection to check.
func (r *InMemory) Ping(_ context.Context) error {
	return nil
}
