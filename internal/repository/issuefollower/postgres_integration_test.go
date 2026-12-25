package issuefollower

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
)

func TestFollowingTogetherReachesEveryoneAndLeavesAMutedIssueMuted(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_follower")
	followers := New(client)
	ctx := context.Background()
	workspaceID, teamID, stateID, issueID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	rae, noor, ines := uuid.New(), uuid.New(), uuid.New()

	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO accounts (id, status, kind, email, display_name, timezone)
SELECT id, 'active', 'person', id || '@example.test', 'Somebody', 'UTC' FROM unnest($1::uuid[]) AS id`,
			[]any{[]string{rae.String(), noor.String(), ines.String()}}},
		{"INSERT INTO workspaces (id, slug, name) VALUES ($1, 'northwind', 'Northwind')", []any{workspaceID}},
		{`INSERT INTO workspace_memberships (workspace_id, account_id, role, source)
SELECT $1, id, 'member', 'manual' FROM accounts`, []any{workspaceID}},
		{"INSERT INTO workspace_teams (id, workspace_id, key, name) VALUES ($1, $2, 'ENG', 'Engineering')",
			[]any{teamID, workspaceID}},
		{`INSERT INTO workspace_workflow_states (id, workspace_id, team_id, name, category, position)
VALUES ($1, $2, $3, 'Todo', 'not_started', 1)`, []any{stateID, workspaceID, teamID}},
		{`INSERT INTO workspace_issues (id, workspace_id, team_id, number, title, state_id, reference_key, rank)
VALUES ($1, $2, $3, 1, 'Uploads fail', $4, 'ENG', 'n')`, []any{issueID, workspaceID, teamID, stateID}},
	} {
		if _, err := client.ExecContext(ctx, statement.query, statement.args...); err != nil {
			t.Fatalf("lay the issue: %v", err)
		}
	}

	muted := entity.IssueFollower{
		IssueID: issueID, WorkspaceID: workspaceID, AccountID: noor, State: entity.FollowStateMuted,
	}
	if err := followers.SetState(ctx, muted); err != nil {
		t.Fatalf("mute: %v", err)
	}

	if err := followers.FollowAll(ctx, workspaceID, issueID, []uuid.UUID{rae, noor, ines, rae}); err != nil {
		t.Fatalf("follow: %v", err)
	}

	listed, err := followers.List(ctx, issueID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	states := map[uuid.UUID]entity.FollowState{}
	for _, follower := range listed {
		states[follower.AccountID] = follower.State
	}

	if len(listed) != 3 || states[rae] != entity.FollowStateFollowing ||
		states[ines] != entity.FollowStateFollowing || states[noor] != entity.FollowStateMuted {
		t.Errorf("followers = %v, want two following and the muted one left alone", states)
	}
}
