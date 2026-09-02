package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/ramandeep-singh/config-service/internal/domain"
	"github.com/ramandeep-singh/config-service/internal/repository"
)

// validLogLevels is the closed set of accepted log level values.
var validLogLevels = map[string]bool{
	"DEBUG": true,
	"INFO":  true,
	"WARN":  true,
	"ERROR": true,
}

// ValidationError wraps field-level validation failures.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("field %q: %s", e.Field, e.Message)
}

// Service orchestrates business logic for config operations.
// Validation lives here, not in the handler or repository.
type Service struct {
	repo repository.Repository
}

// New creates a Service backed by the given Repository.
func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

// GetConfig retrieves a Config by ID.
// Returns repository.ErrNotFound if no record exists.
func (s *Service) GetConfig(ctx context.Context, id string) (*domain.Config, error) {
	if id == "" {
		return nil, &ValidationError{Field: "id", Message: "must not be empty"}
	}
	cfg, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

// UpsertConfig validates and persists a Config record.
// Returns (true, nil) on insert, (false, nil) on update.
func (s *Service) UpsertConfig(ctx context.Context, cfg *domain.Config) (inserted bool, err error) {
	if err := validate(cfg); err != nil {
		return false, err
	}
	return s.repo.Upsert(ctx, cfg)
}

// Ping delegates to the repository's connectivity check.
func (s *Service) Ping(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

// validate enforces business rules on a Config before persistence.
func validate(cfg *domain.Config) error {
	if cfg.ID == "" {
		return &ValidationError{Field: "id", Message: "must not be empty"}
	}
	if cfg.Host == "" {
		return &ValidationError{Field: "host", Message: "must not be empty"}
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return &ValidationError{Field: "port", Message: "must be between 1 and 65535"}
	}
	if cfg.AppName == "" {
		return &ValidationError{Field: "app_name", Message: "must not be empty"}
	}
	if !validLogLevels[cfg.LogLevel] {
		return &ValidationError{Field: "log_level", Message: "must be one of DEBUG, INFO, WARN, ERROR"}
	}
	return nil
}

// IsNotFound reports whether err is a repository not-found error.
func IsNotFound(err error) bool {
	return errors.Is(err, repository.ErrNotFound)
}

// IsValidation reports whether err is a ValidationError.
func IsValidation(err error) bool {
	var ve *ValidationError
	return errors.As(err, &ve)
}
