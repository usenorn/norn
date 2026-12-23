package issue

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
)

func planOf(t *testing.T, client *postgres.Client, statement string, args ...any) string {
	t.Helper()

	ctx := context.Background()

	conn, err := client.Conn(ctx)
	if err != nil {
		t.Fatalf("take a connection: %v", err)
	}

	defer func() { _ = conn.Close() }()

	for _, setting := range []string{
		"SET enable_seqscan = off",
		"SET enable_bitmapscan = off",
		"SET enable_sort = off",
		"SET enable_incremental_sort = off",
	} {
		if _, err := conn.ExecContext(ctx, setting); err != nil {
			t.Fatalf("%s: %v", setting, err)
		}
	}

	rows, err := conn.QueryContext(ctx, "EXPLAIN (COSTS OFF) "+statement, args...)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}

	defer func() { _ = rows.Close() }()

	var plan strings.Builder

	for rows.Next() {
		var line string

		if err := rows.Scan(&line); err != nil {
			t.Fatalf("read the plan: %v", err)
		}

		plan.WriteString(line + "\n")
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("read the plan: %v", err)
	}

	return plan.String()
}

func TestEverySingleKeySortIsReadInOrderFromAnIndex(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_plans")
	repository := &issueRepository{db: client}
	scope := entity.TeamScope{WorkspaceID: uuid.New(), AllTeams: true, IncludePrivate: true}

	indexed := []entity.IssueSortField{
		entity.IssueSortFieldCreatedAt,
		entity.IssueSortFieldUpdatedAt,
		entity.IssueSortFieldPriority,
		entity.IssueSortFieldDueOn,
		entity.IssueSortFieldEstimate,
		entity.IssueSortFieldRank,
	}

	for _, field := range indexed {
		for _, descending := range []bool{false, true} {
			statement, args := repository.pageStatement(scope, entity.IssuePage{
				Limit:    50,
				Statuses: []entity.IssueStatus{entity.IssueStatusActive},
				Sort:     []entity.IssueSort{{Field: field, Descending: descending}},
			})

			plan := planOf(t, client, statement, args...)

			if strings.Contains(plan, "Sort") {
				t.Errorf(
					"sorting by %s (descending=%t) sorts the whole workspace before it can return a "+
						"page:\n%s", field, descending, plan,
				)
			}
		}
	}
}

func populatedWorkspace(t *testing.T, client *postgres.Client) uuid.UUID {
	t.Helper()

	ctx := context.Background()
	workspaceID := uuid.New()

	for _, fixture := range []struct {
		query string
		args  []any
	}{
		{"INSERT INTO workspaces (id, slug, name) VALUES ($1, $2, 'Northwind')",
			[]any{workspaceID, "northwind-" + workspaceID.String()[:8]}},
		{`INSERT INTO workspace_teams (workspace_id, key, name)
          SELECT $1, 'T' || n, 'Team ' || n FROM generate_series(1, 20) AS n`,
			[]any{workspaceID}},
		{`INSERT INTO workspace_workflow_states (workspace_id, team_id, name, category, position)
          SELECT $1, t.id, 'State ' || n, 'not_started', n
          FROM workspace_teams t, generate_series(1, 2) AS n
          WHERE t.workspace_id = $1`,
			[]any{workspaceID}},
		{`INSERT INTO workspace_issues (workspace_id, team_id, number, title, state_id, reference_key, rank, priority)
          SELECT $1, s.team_id, s.position * 1000 + n, 'Issue ' || n, s.id, t.key,
                 lpad((row_number() OVER ())::text, 8, '0'),
                 (ARRAY['urgent','high','medium','low','none'])[1 + n % 5]
          FROM workspace_workflow_states s
          JOIN workspace_teams t ON t.id = s.team_id
          CROSS JOIN generate_series(1, 125) AS n
          WHERE s.workspace_id = $1`,
			[]any{workspaceID}},
		{"ANALYZE workspace_issues", nil},
	} {
		if _, err := client.ExecContext(ctx, fixture.query, fixture.args...); err != nil {
			t.Fatalf("write the fixture: %v", err)
		}
	}

	return workspaceID
}

func TestEachSoughtGroupIsReadFromTheIndexThatOrdersIt(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_plans")
	repository := &issueRepository{db: client}
	scope := entity.TeamScope{WorkspaceID: populatedWorkspace(t, client), AllTeams: true, IncludePrivate: true}

	indexes := map[entity.IssueGroupBy]string{
		entity.IssueGroupByState:    "workspace_issues_state_rank_idx",
		entity.IssueGroupByPriority: "workspace_issues_priority_rank_idx",
		entity.IssueGroupByAssignee: "workspace_issues_assignee_rank_idx",
		entity.IssueGroupByTeam:     "workspace_issues_team_rank_idx",
		entity.IssueGroupByProject:  "workspace_issues_project_rank_idx",
		entity.IssueGroupByCycle:    "workspace_issues_cycle_rank_idx",
	}

	for group := range seekColumns {
		index, known := indexes[group]
		if !known {
			t.Errorf("grouping by %s is sought but no index is named for it here", group)

			continue
		}

		key := uuid.NewString()
		if group == entity.IssueGroupByPriority {
			key = string(entity.IssuePriorityHigh)
		}

		statement, args := repository.groupPageStatement(
			scope,
			entity.IssuePage{
				Limit:    200,
				PerGroup: 50,
				Statuses: []entity.IssueStatus{entity.IssueStatusActive},
				Sort:     []entity.IssueSort{{Field: entity.IssueSortFieldRank}},
			},
			group,
			[]entity.IssueGroupTally{{Key: key, Issues: entity.IssueGroupSeekFloor + 1}},
		)

		if plan := planOf(t, client, statement, args...); !strings.Contains(plan, index) {
			t.Errorf("a board grouped by %s does not read its columns from %s:\n%s", group, index, plan)
		}
	}
}
