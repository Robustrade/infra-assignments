package service

import (
	"context"

	"config-service/internal/domain"
	"config-service/internal/repository"
)

// Service implements business logic for Config operations. It sits between the
// HTTP handlers and the repository, owning validation and any future
// cross-cutting rules so handlers stay thin.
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
func (s *Service) UpsertConfig(ctx context.Context, cfg *domain.Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	return s.repo.Upsert(ctx, cfg)
}

// Ready reports whether backing dependencies are healthy. When the repository
// talks to an external store it is pinged; otherwise readiness is always true.
func (s *Service) Ready(ctx context.Context) error {
	if p, ok := s.repo.(repository.Pinger); ok {
		return p.Ping(ctx)
	}
	return nil
}
