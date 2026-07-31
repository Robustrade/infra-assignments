package service

import (
	"context"
	"fmt"

	"config-service/internal/model"
	"config-service/internal/repository"
)

// ConfigService holds business logic. Today that's thin (mostly
// validation + delegation), but this is the seam where things like
// default values, auditing, or cache invalidation would go later
// without touching HTTP handlers or SQL.
type ConfigService struct {
	repo *repository.ConfigRepository
}

func NewConfigService(repo *repository.ConfigRepository) *ConfigService {
	return &ConfigService{repo: repo}
}

func (s *ConfigService) GetConfig(ctx context.Context, id string) (*model.Config, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *ConfigService) UpsertConfig(ctx context.Context, c *model.Config) (*model.Config, error) {
	if errs := c.Validate(); len(errs) > 0 {
		return nil, &ValidationError{Errors: errs}
	}
	return s.repo.Upsert(ctx, c)
}

// ValidationError carries all field errors at once so the handler
// can return them together instead of failing fast on the first one.
type ValidationError struct {
	Errors []string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed: %v", e.Errors)
}
