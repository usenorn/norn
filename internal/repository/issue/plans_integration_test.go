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

			plan := postgrestest.OrderedPlan(t, client, statement, args...)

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

		if plan := postgrestest.OrderedPlan(t, client, statement, args...); !strings.Contains(plan, index) {
			t.Errorf("a board grouped by %s does not read its columns from %s:\n%s", group, index, plan)
		}
	}
}

func TestABoardOrderedByPriorityOrDueDateReadsItsColumnsInOrder(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_plans")
	repository := &issueRepository{db: client}
	scope := entity.TeamScope{WorkspaceID: populatedWorkspace(t, client), AllTeams: true, IncludePrivate: true}

	for index, asked := range map[string]struct {
		group entity.IssueGroupBy
		order entity.IssueSortField
	}{
		"workspace_issues_state_priority_idx":    {entity.IssueGroupByState, entity.IssueSortFieldPriority},
		"workspace_issues_state_due_idx":         {entity.IssueGroupByState, entity.IssueSortFieldDueOn},
		"workspace_issues_assignee_priority_idx": {entity.IssueGroupByAssignee, entity.IssueSortFieldPriority},
		"workspace_issues_assignee_due_idx":      {entity.IssueGroupByAssignee, entity.IssueSortFieldDueOn},
	} {
		statement, args := repository.groupPageStatement(
			scope,
			entity.IssuePage{
				Limit: 200, PerGroup: 25,
				Statuses: []entity.IssueStatus{entity.IssueStatusActive},
				Sort: []entity.IssueSort{
					{Field: asked.order}, {Field: entity.IssueSortFieldCreatedAt, Descending: true},
				},
			},
			asked.group,
			[]entity.IssueGroupTally{{Key: uuid.NewString(), Issues: entity.IssueGroupSeekFloor + 1}},
		)

		if plan := postgrestest.OrderedPlan(t, client, statement, args...); !strings.Contains(plan, index) {
			t.Errorf("a board by %s ordered by %s does not read %s:\n%s", asked.group, asked.order, index, plan)
		}
	}
}

func TestTypingAReferenceFindsTheIssueThatCarriesIt(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_plans")
	repository := &issueRepository{db: client}
	scope := entity.TeamScope{WorkspaceID: populatedWorkspace(t, client), AllTeams: true, IncludePrivate: true}
	ctx := context.Background()

	if _, err := client.ExecContext(
		ctx,
		"INSERT INTO workspace_teams (workspace_id, key, name) VALUES ($1, 'NW', 'Northwind')",
		scope.WorkspaceID,
	); err != nil {
		t.Fatalf("add the team: %v", err)
	}

	if _, err := client.ExecContext(
		ctx,
		"UPDATE workspace_issues SET reference_key = 'NW' WHERE workspace_id = $1 AND reference_key = 'T3'",
		scope.WorkspaceID,
	); err != nil {
		t.Fatalf("name the team: %v", err)
	}

	for typed, want := range map[string]int{"NW-1005": 1, "nw 1005": 1, "#1005": 20, "NW-9": 0, "Issue": 50} {
		statement, args := repository.pageStatement(scope, entity.IssuePage{
			Limit:    50,
			Statuses: []entity.IssueStatus{entity.IssueStatusActive},
			Text:     entity.ParseSearchQuery(typed),
			Sort:     []entity.IssueSort{{Field: entity.IssueSortFieldUpdatedAt, Descending: true}},
		})

		var found int

		if err := client.QueryRowContext(
			ctx, "SELECT count(*) FROM ("+statement+") AS page", args...,
		).Scan(&found); err != nil {
			t.Fatalf("list %q: %v", typed, err)
		}

		if found != want {
			t.Errorf("typing %q lists %d issues, want %d", typed, found, want)
		}
	}
}
