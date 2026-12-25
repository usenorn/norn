package workspace_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	workspacerepo "github.com/usenorn/norn/internal/repository/workspace"
)

func TestAPurgeRunsForAsLongAsTheWorkspaceNeeds(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_workspace_purge")
	ctx := context.Background()
	repository := workspacerepo.New(client)
	workspaceID := uuid.New()

	if _, err := client.ExecContext(
		ctx, `INSERT INTO workspaces (id, slug, name) VALUES ($1, 'large', 'Large')`, workspaceID.String(),
	); err != nil {
		t.Fatalf("insert workspace: %v", err)
	}

	if err := repository.Purge(ctx, workspaceID); !errors.Is(err, postgres.ErrNoTransaction) {
		t.Fatalf("a purge outside a transaction returned %v, want %v", err, postgres.ErrNoTransaction)
	}

	if err := client.WithTx(ctx, func(ctx context.Context) error {
		if _, err := client.Querier(ctx).ExecContext(ctx, "SET LOCAL statement_timeout = '90s'"); err != nil {
			return err
		}

		if err := repository.Purge(ctx, workspaceID); err != nil {
			return err
		}

		var limit string
		if err := client.Querier(ctx).QueryRowContext(ctx, "SHOW statement_timeout").Scan(&limit); err != nil {
			return err
		}

		if limit != "0" {
			t.Errorf("the purge ran under a statement timeout of %s, want none", limit)
		}

		return nil
	}); err != nil {
		t.Fatalf("purge: %v", err)
	}

	if _, err := repository.GetByID(ctx, workspaceID); !errors.Is(err, entity.ErrWorkspaceNotFound) {
		t.Fatalf("reading a purged workspace returned %v, want %v", err, entity.ErrWorkspaceNotFound)
	}
}
