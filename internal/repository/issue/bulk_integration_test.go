package issue

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	"github.com/usenorn/norn/internal/repository"
)

const storedIssueQuery = `
SELECT row(state_id, priority, assignee_account_id, cycle_id, state_entered_at, completed_at,
           status, archived_at, deletion_requested_at, purge_after, version, field_versions, updated_at)::text
FROM workspace_issues WHERE id = $1`

func storedIssue(t *testing.T, client *postgres.Client, issueID uuid.UUID) string {
	t.Helper()

	var row string
	if err := client.QueryRowContext(context.Background(), storedIssueQuery, issueID.String()).Scan(&row); err != nil {
		t.Fatalf("read the issue back: %v", err)
	}

	return row
}

func pairOnOneTeam(t *testing.T, client *postgres.Client, workspaceID uuid.UUID) (uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()

	var first, second, state uuid.UUID
	if err := client.QueryRowContext(context.Background(), `
SELECT a.id, b.id, a.state_id
FROM workspace_issues a
JOIN workspace_issues b ON b.state_id = a.state_id AND b.priority = a.priority AND b.id <> a.id
WHERE a.workspace_id = $1
LIMIT 1`, workspaceID).Scan(&first, &second, &state); err != nil {
		t.Fatalf("find two alike issues: %v", err)
	}

	return first, second, state
}

func TestABatchLeavesAnIssueExactlyAsTheSingleChangeWould(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_bulk")
	issues := &issueRepository{db: client}
	workspaceID := populatedWorkspace(t, client)
	alone, batched, stateID := pairOnOneTeam(t, client, workspaceID)
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Microsecond)
	urgent := entity.IssuePriorityUrgent
	archivedAt := at.Add(-time.Hour)
	archived := entity.IssueLifecycle{Status: entity.IssueStatusArchived, ArchivedAt: &archivedAt}

	version := 1

	for name, change := range map[string]struct {
		single func(version int) (entity.Issue, error)
		batch  func(at repository.IssueVersion) ([]uuid.UUID, error)
	}{
		"state": {
			func(version int) (entity.Issue, error) {
				return issues.Update(ctx, alone, version, entity.IssueChange{StateID: &stateID},
					&entity.StateTimestamps{StateEnteredAt: at, CompletedAt: &at}, at)
			},
			func(current repository.IssueVersion) ([]uuid.UUID, error) {
				return issues.UpdateAll(ctx, []repository.IssueUpdate{{
					IssueVersion: current, Timestamps: &entity.StateTimestamps{StateEnteredAt: at, CompletedAt: &at},
				}}, repository.IssueSharedChange{StateID: &stateID}, at)
			},
		},
		"priority, assignee and cycle": {
			func(version int) (entity.Issue, error) {
				return issues.Update(ctx, alone, version, entity.IssueChange{
					Priority: &urgent, ClearAssignee: true, ClearCycle: true,
				}, nil, at)
			},
			func(current repository.IssueVersion) ([]uuid.UUID, error) {
				return issues.UpdateAll(ctx, []repository.IssueUpdate{{IssueVersion: current}},
					repository.IssueSharedChange{Priority: &urgent, ClearAssignee: true, ClearCycle: true}, at)
			},
		},
		"labels": {
			func(version int) (entity.Issue, error) { return issues.StampLabels(ctx, alone, version, at) },
			func(current repository.IssueVersion) ([]uuid.UUID, error) {
				return issues.StampLabelsAll(ctx, []repository.IssueVersion{current}, at)
			},
		},
		"status": {
			func(version int) (entity.Issue, error) { return issues.SetStatus(ctx, alone, version, archived, at) },
			func(current repository.IssueVersion) ([]uuid.UUID, error) {
				return issues.SetStatusAll(ctx, []repository.IssueStatusUpdate{{IssueVersion: current, Lifecycle: archived}}, at)
			},
		},
	} {
		if _, err := change.single(version); err != nil {
			t.Fatalf("%s alone: %v", name, err)
		}

		written, err := change.batch(repository.IssueVersion{IssueID: batched, Version: version})
		if err != nil || len(written) != 1 || written[0] != batched {
			t.Fatalf("%s in a batch wrote %v, %v", name, written, err)
		}

		if single, batch := storedIssue(t, client, alone), storedIssue(t, client, batched); single != batch {
			t.Errorf("%s differs:\nalone %s\nbatch %s", name, single, batch)
		}

		version++
	}
}

func TestABatchSkipsAnIssueSomebodyElseChangedFirst(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_bulk")
	issues := &issueRepository{db: client}
	fresh, stale, _ := pairOnOneTeam(t, client, populatedWorkspace(t, client))
	urgent := entity.IssuePriorityUrgent

	written, err := issues.UpdateAll(context.Background(), []repository.IssueUpdate{
		{IssueVersion: repository.IssueVersion{IssueID: fresh, Version: 1}},
		{IssueVersion: repository.IssueVersion{IssueID: stale, Version: 7}},
	}, repository.IssueSharedChange{Priority: &urgent}, time.Now().UTC())
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	if len(written) != 1 || written[0] != fresh {
		t.Errorf("wrote %v, want only %s", written, fresh)
	}
}
