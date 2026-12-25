package search

import (
	"context"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	"github.com/usenorn/norn/internal/repository"
)

func TestEveryKindIsFoundTogetherAsItIsAloneAndInTheOrderAsked(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_search_kinds")
	search := New(client)
	ctx := context.Background()
	workspaceID, accountID := uuid.New(), uuid.New()

	for _, fixture := range []struct {
		query string
		args  []any
	}{
		{"INSERT INTO workspaces (id, slug, name) VALUES ($1, 'northwind', 'Northwind')", []any{workspaceID}},
		{`INSERT INTO accounts (id, status, kind, email, display_name, timezone)
          VALUES ($1, 'active', 'person', 'rae@northwind.test', 'Relay Rae', 'UTC')`, []any{accountID}},
		{"INSERT INTO workspace_memberships (workspace_id, account_id, role) VALUES ($1, $2, 'admin')",
			[]any{workspaceID, accountID}},
		{"INSERT INTO workspace_teams (workspace_id, key, name) VALUES ($1, 'REL', 'Relay')", []any{workspaceID}},
		{"INSERT INTO workspace_projects (workspace_id, slug, name) VALUES ($1, 'relay', 'Relay')", []any{workspaceID}},
		{`INSERT INTO workspace_workflow_states (workspace_id, team_id, name, category, position)
          SELECT $1, id, 'Todo', 'not_started', 1 FROM workspace_teams WHERE workspace_id = $1`, []any{workspaceID}},
		{`INSERT INTO workspace_issues (workspace_id, team_id, number, title, state_id, reference_key, rank)
          SELECT $1, s.team_id, n, 'Relay drops frame ' || n, s.id, 'REL', n::text
          FROM workspace_workflow_states s, generate_series(1, 4) AS n WHERE s.workspace_id = $1`, []any{workspaceID}},
		{`INSERT INTO workspace_docs (workspace_id, title, content, markdown, visibility, author_account_id, status)
          VALUES ($1, 'Relay runbook', '{}'::jsonb, 'Restart the relay.', 'workspace', $2, 'active')`,
			[]any{workspaceID, accountID}},
	} {
		if _, err := client.ExecContext(ctx, fixture.query, fixture.args...); err != nil {
			t.Fatalf("write the fixture: %v", err)
		}
	}

	asked := func(kinds ...entity.SearchKind) repository.SearchRequest {
		return repository.SearchRequest{
			WorkspaceID: workspaceID, AccountID: accountID, Query: entity.ParseSearchQuery("relay"),
			Kinds: kinds, Limit: 3,
			Scope:    entity.TeamScope{WorkspaceID: workspaceID, AllTeams: true},
			Audience: repository.SearchAudience{AllProjects: true},
		}
	}

	together, err := search.Search(ctx, asked(append([]entity.SearchKind{"nothing"}, entity.SearchKinds()...)...))
	if err != nil {
		t.Fatalf("Search: %v", err)
	}

	var alone []entity.SearchGroup

	for _, kind := range entity.SearchKinds() {
		groups, err := search.Search(ctx, asked(kind))
		if err != nil {
			t.Fatalf("search %s: %v", kind, err)
		}

		if len(groups[0].Results) == 0 && kind != entity.SearchKindComment {
			t.Errorf("%s found nothing, so this proves nothing about it", kind)
		}

		alone = append(alone, groups...)
	}

	if !reflect.DeepEqual(together, alone) {
		t.Errorf("together\n%+v\nalone\n%+v", together, alone)
	}

	if !together[0].More || len(together[0].Results) != 3 {
		t.Errorf("issues came back as %+v, want three and word of a fourth", together[0])
	}
}
