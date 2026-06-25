package service

import (
	"context"
	"fmt"
	"strings"

	"config-service/internal/domain"
	"config-service/internal/repository"
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetConfig(ctx context.Context, id string) (*domain.Config, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("config id must not be empty")
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) UpsertConfig(ctx context.Context, cfg *domain.Config) (*domain.Config, error) {
	if err := validate(cfg); err != nil {
		return nil, err
	}
	return s.repo.Upsert(ctx, cfg)
}

func (s *Service) HealthCheck(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

var validLogLevels = map[string]bool{
	"TRACE": true,
	"DEBUG": true,
	"INFO":  true,
	"WARN":  true,
	"ERROR": true,
	"FATAL": true,
}

func validate(cfg *domain.Config) error {
	if strings.TrimSpace(cfg.ID) == "" {
		return &ValidationError{Message: "id is required"}
	}
	if strings.TrimSpace(cfg.Host) == "" {
		return &ValidationError{Message: "host is required"}
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return &ValidationError{Message: fmt.Sprintf("port must be between 1 and 65535, got %d", cfg.Port)}
	}
	if strings.TrimSpace(cfg.AppName) == "" {
		return &ValidationError{Message: "app_name is required"}
	}
	cfg.LogLevel = strings.ToUpper(strings.TrimSpace(cfg.LogLevel))
	if !validLogLevels[cfg.LogLevel] {
		return &ValidationError{Message: "log_level must be one of: TRACE, DEBUG, INFO, WARN, ERROR, FATAL"}
	}
	return nil
}
