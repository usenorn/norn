package team

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
)

func TestTeamsAreFoundTogetherAndAMissingOneIsLeftOut(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_team")
	teams := New(client)
	ctx := context.Background()
	workspaceID, platform, design, other := uuid.New(), uuid.New(), uuid.New(), uuid.New()

	if _, err := client.ExecContext(ctx, `
WITH workspace AS (INSERT INTO workspaces (id, slug, name) VALUES ($1, 'northwind', 'Northwind') RETURNING id)
INSERT INTO workspace_teams (id, workspace_id, key, name)
SELECT team.id, workspace.id, team.key, team.name
FROM workspace, (VALUES ($2::uuid, 'PLT', 'Platform'), ($3::uuid, 'DSN', 'Design'), ($4::uuid, 'OTH', 'Other'))
    AS team (id, key, name)`, workspaceID, platform, design, other); err != nil {
		t.Fatalf("lay the teams: %v", err)
	}

	found, err := teams.ListByIDs(ctx, []uuid.UUID{platform, uuid.New(), design})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	names := map[uuid.UUID]string{}
	for _, team := range found {
		names[team.ID] = team.Name
	}

	if len(found) != 2 || names[platform] != "Platform" || names[design] != "Design" {
		t.Errorf("found %v, want Platform and Design", names)
	}
}
