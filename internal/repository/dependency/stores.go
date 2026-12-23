package dependency

import (
	"context"
	"fmt"

	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/pkg/valkey"
	"github.com/usenorn/norn/internal/repository"
)

type stores struct {
	db    *postgres.Client
	cache *valkey.Client
}

func New(db *postgres.Client, cache *valkey.Client) repository.Dependency {
	return &stores{db: db, cache: cache}
}

func (s *stores) Reach(ctx context.Context) error {
	if _, err := s.db.Querier(ctx).ExecContext(ctx, "SELECT 1"); err != nil {
		return fmt.Errorf("reach postgres: %w", err)
	}

	if err := s.cache.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("reach valkey: %w", err)
	}

	return nil
}
