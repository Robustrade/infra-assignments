// Storage contract for configuration records. Two implementations exist —
// Postgres for real deployments and Memory for tests and un-provisioned local
// runs — which is why this seam is an interface. Ping belongs here because
// readiness is a storage question: the pod is only ready when its dependency
// answers. Close is deliberately absent; only the Postgres implementation owns
// a resource, and the wiring layer type-asserts io.Closer for it.

package repository

import (
	"context"
	"errors"

	"config-service/internal/domain"
)

var ErrNotFound = errors.New("config not found")

type Repository interface {
	Get(ctx context.Context, id string) (*domain.Config, error)
	Upsert(ctx context.Context, cfg *domain.Config) error
	Ping(ctx context.Context) error
}
