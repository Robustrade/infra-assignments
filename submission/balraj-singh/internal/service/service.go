// Business-logic seam between the HTTP layer and storage. It is intentionally
// thin today — the operations are a lookup, an upsert and a health probe — but
// it is the place where cross-cutting rules (auditing, caching, authorisation)
// would land without either handlers or repositories growing them. Record
// validation is not here: it belongs to the domain type and is invoked at the
// trust boundary in the handler.

package service

import (
	"context"

	"config-service/internal/domain"
	"config-service/internal/repository"
)

type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetConfig(ctx context.Context, id string) (*domain.Config, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) UpsertConfig(ctx context.Context, cfg *domain.Config) error {
	return s.repo.Upsert(ctx, cfg)
}

func (s *Service) HealthCheck(ctx context.Context) error {
	return s.repo.Ping(ctx)
}
