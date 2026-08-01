package service

import (
	"context"
	"fmt"

	"config-service/internal/domain"
	"config-service/internal/repository"
)

// Service implements business logic for Config operations. It owns
// validation; handlers and the repository stay unaware of business rules.
type Service struct {
	repo repository.Repository
}

// New creates a Service backed by the given repository.
func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

// GetConfig retrieves a Config by ID. Returns repository.ErrNotFound when
// no record exists for id.
func (s *Service) GetConfig(ctx context.Context, id string) (*domain.Config, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}
	return s.repo.Get(ctx, id)
}

// UpsertConfig validates and persists a Config record, creating it if new
// or replacing it in place if the ID already exists.
func (s *Service) UpsertConfig(ctx context.Context, cfg *domain.Config) error {
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("%w: %s", domain.ErrValidation, err)
	}
	return s.repo.Upsert(ctx, cfg)
}

// Ready reports whether the service's dependencies (the database) are
// reachable, distinct from liveness which only reflects process health.
func (s *Service) Ready(ctx context.Context) error {
	return s.repo.Ping(ctx)
}
