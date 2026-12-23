package readiness

import (
	"context"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/repository"
	"github.com/usenorn/norn/internal/service"
)

type storesReadiness struct {
	stores repository.Dependency
}

func New(stores repository.Dependency) service.Readiness {
	return &storesReadiness{stores: stores}
}

func (s *storesReadiness) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, entity.ReadinessTimeout)
	defer cancel()

	return s.stores.Reach(ctx)
}
