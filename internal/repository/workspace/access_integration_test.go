package workspace_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	workspacerepo "github.com/usenorn/norn/internal/repository/workspace"
)

func TestAccessAnswersWhoMayEnterAWorkspaceAndHow(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_workspace_access")
	ctx := context.Background()
	repository := workspacerepo.New(client)

	workspaceID, member, stopped, outsider := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	run := func(statement string, args ...any) {
		t.Helper()

		if _, err := client.ExecContext(ctx, statement, args...); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}

	run(`INSERT INTO workspaces (id, slug, name) VALUES ($1, 'access', 'Access')`, workspaceID.String())

	for _, accountID := range []uuid.UUID{member, stopped, outsider} {
		run(
			`INSERT INTO accounts (id, status, email, display_name, timezone) VALUES ($1, 'active', $2, 'Someone', 'UTC')`,
			accountID.String(), accountID.String()+"@example.com",
		)
	}

	run(
		`INSERT INTO workspace_memberships (id, workspace_id, account_id, role) VALUES ($1, $2, $3, 'viewer')`,
		uuid.NewString(), workspaceID.String(), member.String(),
	)
	run(
		`INSERT INTO workspace_memberships (id, workspace_id, account_id, role, source, deactivated_at)
		 VALUES ($1, $2, $3, 'admin', 'directory', now())`,
		uuid.NewString(), workspaceID.String(), stopped.String(),
	)

	read := func(accountID uuid.UUID) entity.WorkspaceAccess {
		t.Helper()

		access, err := repository.GetAccess(ctx, workspaceID, accountID)
		if err != nil {
			t.Fatalf("GetAccess: %v", err)
		}

		if access.Workspace.ID != workspaceID || access.Workspace.Slug != "access" {
			t.Fatalf("access names workspace %+v, want the one asked for", access.Workspace)
		}

		return access
	}

	if got := read(member); !got.Member || got.Deactivated || got.Role != entity.MembershipRoleViewer {
		t.Errorf("a live viewer reads as %+v", got)
	}

	if got := read(stopped); !got.Member || !got.Deactivated {
		t.Errorf("a deactivated member reads as %+v, want one that is refused", got)
	}

	if got := read(outsider); got.Member || got.Role != "" {
		t.Errorf("an account outside the workspace reads as %+v, want no membership", got)
	}

	if got := read(member).Enforcement; got != entity.AuthEnforcementAny {
		t.Errorf("a workspace with no policy enforces %q, want the default", got)
	}

	run(
		`INSERT INTO workspace_auth_policies (workspace_id, enforcement) VALUES ($1, $2)`,
		workspaceID.String(), string(entity.AuthEnforcementSSO),
	)

	if got := read(member).Enforcement; got != entity.AuthEnforcementSSO {
		t.Errorf("a workspace that requires SSO enforces %q", got)
	}

	if _, err := repository.GetAccess(ctx, uuid.New(), member); !errors.Is(err, entity.ErrWorkspaceNotFound) {
		t.Errorf("an unknown workspace answers %v, want ErrWorkspaceNotFound", err)
	}
}
