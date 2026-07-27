package repository

import (
	"context"
	"sync"

	"config-service/internal/domain"
)

// InMemory is a thread-safe, in-memory Repository implementation used for unit
// tests and as a fallback when DATABASE_URL is not configured.
type InMemory struct {
	mu   sync.RWMutex
	data map[string]domain.Config
}

// NewInMemory returns an initialised InMemory repository.
func NewInMemory() *InMemory {
	return &InMemory{data: make(map[string]domain.Config)}
}

// Get retrieves a Config by its ID. Returns ErrNotFound when absent. A copy is
// returned so callers cannot mutate stored state through the returned pointer.
func (r *InMemory) Get(_ context.Context, id string) (*domain.Config, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cfg, ok := r.data[id]
	if !ok {
		return nil, ErrNotFound
	}
	out := cfg
	return &out, nil
}

// Upsert creates or replaces a Config record by value.
func (r *InMemory) Upsert(_ context.Context, cfg *domain.Config) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[cfg.ID] = *cfg
	return nil
}
