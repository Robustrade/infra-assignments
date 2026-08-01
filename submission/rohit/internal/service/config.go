package service

import (
	"context"
	"fmt"

	"github.com/example/k8s-config-service/internal/domain"
	"github.com/example/k8s-config-service/internal/repository"
	"go.uber.org/zap"
)

// ConfigService encapsulates business logic for config management.
type ConfigService interface {
	GetConfig(ctx context.Context, id string) (*domain.Config, error)
	UpsertConfig(ctx context.Context, req *domain.UpsertConfigRequest) (*domain.Config, error)
}

type configService struct {
	repo   repository.ConfigRepository
	logger *zap.Logger
}

// NewConfigService constructs the service with its dependencies.
func NewConfigService(repo repository.ConfigRepository, logger *zap.Logger) ConfigService {
	return &configService{repo: repo, logger: logger}
}

func (s *configService) GetConfig(ctx context.Context, id string) (*domain.Config, error) {
	cfg, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service: get config: %w", err)
	}
	s.logger.Info("config retrieved", zap.String("id", id))
	return cfg, nil
}

func (s *configService) UpsertConfig(ctx context.Context, req *domain.UpsertConfigRequest) (*domain.Config, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrInvalidInput, err.Error())
	}
	cfg, err := s.repo.Upsert(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("service: upsert config: %w", err)
	}
	s.logger.Info("config upserted", zap.String("id", req.ID))
	return cfg, nil
}
