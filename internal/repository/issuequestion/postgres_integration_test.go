package issuequestion

import (
	"context"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
)

func TestQuestionsReadForManyIssuesAreThoseReadForEach(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_questions")
	questions := New(client)
	ctx := context.Background()
	workspaceID, accountID, agentID := uuid.New(), uuid.New(), uuid.New()
	first, second, unasked := uuid.New(), uuid.New(), uuid.New()

	for _, fixture := range []struct {
		query string
		args  []any
	}{
		{"INSERT INTO workspaces (id, slug, name) VALUES ($1, 'northwind', 'Northwind')", []any{workspaceID}},
		{`INSERT INTO accounts (id, status, kind, email, display_name, timezone)
          VALUES ($1, 'active', 'person', 'rae@northwind.test', 'Rae', 'UTC')`, []any{accountID}},
		{`INSERT INTO accounts (id, status, kind, email, display_name, timezone)
          VALUES ($1, 'active', 'agent', 'ada@northwind.test', 'Ada', 'UTC')`, []any{agentID}},
		{"INSERT INTO workspace_teams (workspace_id, key, name) VALUES ($1, 'MOB', 'Mobile')", []any{workspaceID}},
		{`INSERT INTO workspace_workflow_states (workspace_id, team_id, name, category, position)
          SELECT $1, id, 'Todo', 'not_started', 1 FROM workspace_teams WHERE workspace_id = $1`, []any{workspaceID}},
		{`INSERT INTO workspace_issues (id, workspace_id, team_id, number, title, state_id, reference_key, rank)
          SELECT asked.id, $1, s.team_id, asked.number, 'Issue', s.id, 'MOB', asked.number::text
          FROM workspace_workflow_states s,
               unnest($2::uuid[]) WITH ORDINALITY AS asked (id, number)
          WHERE s.workspace_id = $1`,
			[]any{workspaceID, []string{first.String(), second.String(), unasked.String()}}},
	} {
		if _, err := client.ExecContext(ctx, fixture.query, fixture.args...); err != nil {
			t.Fatalf("write the fixture: %v", err)
		}
	}

	for _, issueID := range []uuid.UUID{first, second, first, unasked} {
		if _, err := questions.Ask(ctx, entity.IssueQuestion{
			WorkspaceID: workspaceID, IssueID: issueID, AskedByAccountID: agentID, ActorKind: entity.ActorKindAgent,
			Kind: entity.QuestionDecision, Blocking: true, AllowFreeText: true, Question: "Which header?",
		}); err != nil {
			t.Fatalf("ask: %v", err)
		}
	}

	together, err := questions.ListByIssues(ctx, workspaceID, []uuid.UUID{first, second})
	if err != nil {
		t.Fatalf("ListByIssues: %v", err)
	}

	grouped := map[uuid.UUID][]entity.IssueQuestion{}
	for _, question := range together {
		grouped[question.IssueID] = append(grouped[question.IssueID], question)
	}

	if len(together) != 3 {
		t.Fatalf("read %d questions, want the three on the issues asked for", len(together))
	}

	for _, issueID := range []uuid.UUID{first, second} {
		alone, err := questions.ListByIssue(ctx, workspaceID, issueID)
		if err != nil {
			t.Fatalf("ListByIssue: %v", err)
		}

		if !reflect.DeepEqual(grouped[issueID], alone) {
			t.Errorf("together %+v, alone %+v", grouped[issueID], alone)
		}
	}
}
