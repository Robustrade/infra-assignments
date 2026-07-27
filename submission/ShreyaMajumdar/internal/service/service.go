package service

import (
	"context"

	"config-service/internal/domain"
	"config-service/internal/repository"
)

// Service implements business logic for Config operations.
type Service struct {
	repo repository.Repository
}

// New creates a Service backed by the given repository.
func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

// GetConfig retrieves a Config by ID.
func (s *Service) GetConfig(ctx context.Context, id string) (*domain.Config, error) {
	return s.repo.Get(ctx, id)
}

// UpsertConfig validates and then creates or updates a Config record.
// Validation lives here rather than in the handler so it applies to every
// caller of the service, not just the HTTP layer.
func (s *Service) UpsertConfig(ctx context.Context, cfg *domain.Config) error {
	cfg.Normalise()

	if err := cfg.Validate(); err != nil {
		return err
	}

	return s.repo.Upsert(ctx, cfg)
}

// Health reports whether the backing store is reachable.
func (s *Service) Health(ctx context.Context) error {
	return s.repo.Ping(ctx)
}
