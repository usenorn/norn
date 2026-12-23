package workspaceauthpolicy_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	"github.com/usenorn/norn/internal/repository/workspaceauthpolicy"
)

func TestAWorkspaceWithoutAPolicyIsListedWithTheDefault(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_auth_policies")
	ctx := context.Background()

	enforced, untouched := uuid.New(), uuid.New()

	for slug, id := range map[string]uuid.UUID{"enforced": enforced, "untouched": untouched} {
		if _, err := client.ExecContext(
			ctx, `INSERT INTO workspaces (id, slug, name) VALUES ($1, $2, $2)`, id.String(), slug,
		); err != nil {
			t.Fatalf("insert workspace: %v", err)
		}
	}

	if _, err := client.ExecContext(
		ctx,
		`INSERT INTO workspace_auth_policies (workspace_id, enforcement) VALUES ($1, $2)`,
		enforced.String(), string(entity.AuthEnforcementSSO),
	); err != nil {
		t.Fatalf("insert policy: %v", err)
	}

	policies, err := workspaceauthpolicy.New(client).ListByWorkspaceIDs(ctx, []uuid.UUID{enforced, untouched})
	if err != nil {
		t.Fatalf("ListByWorkspaceIDs: %v", err)
	}

	if got := policies[enforced].Enforcement; got != entity.AuthEnforcementSSO {
		t.Errorf("the enforcing workspace reads as %q", got)
	}

	if got := policies[untouched].Enforcement; got != entity.AuthEnforcementAny {
		t.Errorf("a workspace with no policy reads as %q, want the default", got)
	}
}
