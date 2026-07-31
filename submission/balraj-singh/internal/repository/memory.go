// In-memory Repository implementation used by the hermetic test suite and as the
// degraded mode when DATABASE_URL is unset. Records are stored and returned by
// value so a caller can never mutate the map's contents through a shared
// pointer. It holds no external resource, so Ping always succeeds.

package repository

import (
	"context"
	"sync"

	"config-service/internal/domain"
)

type Memory struct {
	mu   sync.RWMutex
	data map[string]domain.Config
}

func NewMemory() *Memory {
	return &Memory{data: make(map[string]domain.Config)}
}

func (r *Memory) Get(_ context.Context, id string) (*domain.Config, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stored, ok := r.data[id]
	if !ok {
		return nil, ErrNotFound
	}

	return &stored, nil
}

func (r *Memory) Upsert(_ context.Context, cfg *domain.Config) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[cfg.ID] = *cfg

	return nil
}

func (r *Memory) Ping(_ context.Context) error {
	return nil
}
