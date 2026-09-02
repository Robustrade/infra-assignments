package repository

import (
	"context"
	"sync"
	"time"

	"github.com/ramandeep-singh/config-service/internal/domain"
)

// InMemory is a thread-safe, in-memory Repository implementation.
// It is used in unit tests as a fast, zero-dependency stand-in.
type InMemory struct {
	mu   sync.RWMutex
	data map[string]*domain.Config
}

// NewInMemory returns an initialised InMemory repository.
func NewInMemory() *InMemory {
	return &InMemory{data: make(map[string]*domain.Config)}
}

// Ping is a no-op for the in-memory implementation.
func (r *InMemory) Ping(_ context.Context) error {
	return nil
}

// Get retrieves a Config by its ID. Returns ErrNotFound when absent.
func (r *InMemory) Get(_ context.Context, id string) (*domain.Config, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cfg, ok := r.data[id]
	if !ok {
		return nil, ErrNotFound
	}

	// Return a copy to prevent external mutation of stored state.
	cp := *cfg
	return &cp, nil
}

// Upsert creates or replaces a Config record.
func (r *InMemory) Upsert(_ context.Context, cfg *domain.Config) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.data[cfg.ID]

	now := time.Now().UTC()
	cp := *cfg
	if !exists {
		cp.CreatedAt = now
	} else {
		cp.CreatedAt = r.data[cfg.ID].CreatedAt
	}
	cp.UpdatedAt = now

	r.data[cfg.ID] = &cp
	*cfg = cp

	return !exists, nil
}
