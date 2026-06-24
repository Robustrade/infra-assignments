package repository

import (
	"context"
	"errors"

	"config-service/internal/domain"
)

var ErrNotFound = errors.New("config not found")

type Repository interface {
	Get(ctx context.Context, id string) (*domain.Config, error)
	Upsert(ctx context.Context, cfg *domain.Config) (*domain.Config, error)
	Ping(ctx context.Context) error
}
