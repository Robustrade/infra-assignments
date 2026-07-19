package service

import (
	"context"
	"fmt"

	"config-service/internal/domain"
	"config-service/internal/repository"
)

// Service holds business logic for config records, kept independent of the
// HTTP transport so it can be tested without spinning up a server.
type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetConfig(ctx context.Context, id string) (*domain.Config, error) {
	if id == "" {
		return nil, domain.ErrInvalidID
	}
	return s.repo.Get(ctx, id)
}

// UpsertConfig validates the record then persists it. Returns created=true
// when the record did not previously exist.
func (s *Service) UpsertConfig(ctx context.Context, cfg *domain.Config) (created bool, err error) {
	if err := cfg.Validate(); err != nil {
		return false, err
	}
	created, err = s.repo.Upsert(ctx, cfg)
	if err != nil {
		return false, fmt.Errorf("upsert config: %w", err)
	}
	return created, nil
}

func (s *Service) ReadinessCheck(ctx context.Context) error {
	return s.repo.Ping(ctx)
}
