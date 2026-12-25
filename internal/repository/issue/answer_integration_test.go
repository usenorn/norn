package issue

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
)

func foundID(t *testing.T, client *postgres.Client, query string, args ...any) uuid.UUID {
	t.Helper()

	var id uuid.UUID
	if err := client.QueryRowContext(context.Background(), query, args...).Scan(&id); err != nil {
		t.Fatalf("write the fixture: %v", err)
	}

	return id
}

func TestAWriteAnswersWithTheIssueAsItIsNowStored(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_answer")
	issues := &issueRepository{db: client}
	workspaceID := populatedWorkspace(t, client)
	parentID, issueID, stateID := pairOnOneTeam(t, client, workspaceID)
	scope := entity.TeamScope{WorkspaceID: workspaceID, AllTeams: true}
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Microsecond)

	teamID := foundID(t, client, "SELECT team_id FROM workspace_issues WHERE id = $1", issueID)
	siblingStateID := foundID(t, client,
		"SELECT id FROM workspace_workflow_states WHERE team_id = $1 AND id <> $2 LIMIT 1", teamID, stateID)
	otherStateID := foundID(t, client,
		"SELECT id FROM workspace_workflow_states WHERE workspace_id = $1 AND team_id <> $2 LIMIT 1", workspaceID, teamID)
	otherTeamID := foundID(t, client, "SELECT team_id FROM workspace_workflow_states WHERE id = $1", otherStateID)
	personID := foundID(t, client,
		"INSERT INTO accounts (status, email, display_name, timezone) VALUES ('active', 'rae@northwind.test', 'Rae', 'UTC') RETURNING id")
	projectID := foundID(t, client,
		"INSERT INTO workspace_projects (workspace_id, slug, name) VALUES ($1, 'offline-sync', 'Offline sync') RETURNING id", workspaceID)
	cycleID := foundID(t, client, `
INSERT INTO workspace_cycles (workspace_id, team_id, number, starts_on, ends_on)
VALUES ($1, $2, 4, '2026-01-05', '2026-01-18') RETURNING id`, workspaceID, teamID)
	labelID := foundID(t, client,
		"INSERT INTO workspace_labels (workspace_id, name, color) VALUES ($1, 'Blocker', 'cyan') RETURNING id", workspaceID)

	if _, err := client.ExecContext(ctx, `
INSERT INTO workspace_issue_labels (workspace_id, issue_id, label_id) VALUES ($1, $2, $3)`,
		workspaceID, issueID, labelID); err != nil {
		t.Fatalf("label the issue: %v", err)
	}

	title, description, rank := "Retries drop the key", "The header is lost.", "zz"
	doc := entity.DocumentFromMarkdown(description)
	urgent, estimate, dueOn := entity.IssuePriorityUrgent, 5, "2026-02-03"

	update := func(change entity.IssueChange, timestamps *entity.StateTimestamps) func(int) (entity.Issue, error) {
		return func(version int) (entity.Issue, error) {
			return issues.Update(ctx, issueID, version, change, timestamps, at)
		}
	}

	version := 1

	for _, written := range []struct {
		name  string
		write func(version int) (entity.Issue, error)
		holds func(issue entity.Issue) bool
	}{
		{
			"title", update(entity.IssueChange{Title: &title}, nil),
			func(issue entity.Issue) bool { return issue.Title == title && issue.Rank != rank },
		},
		{
			"description", update(entity.IssueChange{Description: &description, DescriptionDoc: &doc}, nil),
			func(issue entity.Issue) bool { return issue.Title == title && issue.Description == description },
		},
		{
			"state", update(entity.IssueChange{StateID: &siblingStateID},
				&entity.StateTimestamps{StateEnteredAt: at, CompletedAt: &at}),
			func(issue entity.Issue) bool {
				return issue.State.ID == siblingStateID && issue.CompletedAt != nil && issue.CompletedAt.Equal(at)
			},
		},
		{
			"state again", update(entity.IssueChange{StateID: &stateID}, &entity.StateTimestamps{StateEnteredAt: at}),
			func(issue entity.Issue) bool { return issue.State.ID == stateID && issue.CompletedAt == nil },
		},
		{
			"everything else", update(entity.IssueChange{
				Priority: &urgent, Assignee: &personID, Estimate: &estimate, DueOn: &dueOn,
				CycleID: &cycleID, ProjectID: &projectID, Rank: &rank,
			}, nil),
			func(issue entity.Issue) bool {
				return issue.Priority == urgent && issue.AssigneeAccountID == personID && issue.Estimate == estimate &&
					issue.DueOn == dueOn && issue.CycleNumber == 4 &&
					issue.ProjectName == "Offline sync" && issue.Rank == rank && issue.Description == description
			},
		},
		{
			"cleared", update(entity.IssueChange{
				ClearAssignee: true, ClearEstimate: true, ClearDueOn: true, ClearCycle: true, ClearProject: true,
			}, nil),
			func(issue entity.Issue) bool {
				return issue.AssigneeAccountID == uuid.Nil && issue.Estimate == 0 && issue.DueOn == "" &&
					issue.CycleID == uuid.Nil && issue.ProjectID == uuid.Nil && issue.Rank == rank
			},
		},
		{
			"parent",
			func(version int) (entity.Issue, error) {
				return issues.SetParent(ctx, issueID, version, &parentID, 2, at)
			},
			func(issue entity.Issue) bool { return issue.ParentIssueID == parentID && issue.Depth == 2 },
		},
		{
			"labels",
			func(version int) (entity.Issue, error) { return issues.StampLabels(ctx, issueID, version, at) },
			func(issue entity.Issue) bool { return len(issue.Labels) == 1 && issue.Labels[0].ID == labelID },
		},
		{
			"team",
			func(version int) (entity.Issue, error) {
				return issues.MoveToTeam(ctx, issueID, version, otherTeamID, otherStateID,
					entity.StateTimestamps{StateEnteredAt: at}, at)
			},
			func(issue entity.Issue) bool { return issue.TeamID == otherTeamID && issue.State.ID == otherStateID },
		},
		{
			"status",
			func(version int) (entity.Issue, error) {
				return issues.SetStatus(ctx, issueID, version,
					entity.IssueLifecycle{Status: entity.IssueStatusArchived, ArchivedAt: &at}, at)
			},
			func(issue entity.Issue) bool { return issue.Status == entity.IssueStatusArchived },
		},
	} {
		if _, err := written.write(version + 1); !errors.Is(err, entity.ErrIssueStale) {
			t.Fatalf("%s against a version nobody wrote returned %v, want ErrIssueStale", written.name, err)
		}

		answered, err := written.write(version)
		if err != nil {
			t.Fatalf("%s: %v", written.name, err)
		}

		version++

		answered, err = issues.WithSurroundings(ctx, answered, scope)
		if err != nil {
			t.Fatalf("%s: read what surrounds it: %v", written.name, err)
		}

		stored, err := issues.GetVisible(ctx, workspaceID, issueID, scope)
		if err != nil {
			t.Fatalf("%s: read it back: %v", written.name, err)
		}

		if !reflect.DeepEqual(answered, stored) {
			t.Errorf("%s answered\n%+v\nbut stored\n%+v", written.name, answered, stored)
		}

		if stored.Version != version || !written.holds(stored) {
			t.Errorf("%s left %+v", written.name, stored)
		}
	}
}

func TestRanksAreReadOnlyForIssuesInsideTheScope(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_ranks")
	issues := &issueRepository{db: client}
	workspaceID := populatedWorkspace(t, client)
	first, second, _ := pairOnOneTeam(t, client, workspaceID)
	ctx := context.Background()
	teamID := foundID(t, client, "SELECT team_id FROM workspace_issues WHERE id = $1", first)
	elsewhere := foundID(t, client, "SELECT id FROM workspace_issues WHERE team_id <> $1 LIMIT 1", teamID)

	ranks, err := issues.RanksOf(ctx, workspaceID, []uuid.UUID{first, second, elsewhere, uuid.New()},
		entity.TeamScope{WorkspaceID: workspaceID, TeamIDs: []uuid.UUID{teamID}})
	if err != nil {
		t.Fatalf("RanksOf: %v", err)
	}

	if len(ranks) != 2 || ranks[first] == "" || ranks[second] == "" || ranks[first] == ranks[second] {
		t.Errorf("read %v, want the ranks of %s and %s only", ranks, first, second)
	}

	others, err := issues.RanksOf(ctx, uuid.New(), []uuid.UUID{first}, entity.TeamScope{AllTeams: true})
	if err != nil || len(others) != 0 {
		t.Errorf("another workspace read %v, %v, want nothing", others, err)
	}
}

func TestDescribedIssuesReadTogetherAreTheIssuesReadAlone(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_described")
	issues := &issueRepository{db: client}
	workspaceID := populatedWorkspace(t, client)
	first, second, _ := pairOnOneTeam(t, client, workspaceID)
	scope := entity.TeamScope{WorkspaceID: workspaceID, AllTeams: true}
	ctx := context.Background()
	description := "The header is lost."
	doc := entity.DocumentFromMarkdown(description)

	if _, err := issues.Update(ctx, first, 1, entity.IssueChange{
		Description: &description, DescriptionDoc: &doc,
	}, nil, time.Now().UTC()); err != nil {
		t.Fatalf("describe the issue: %v", err)
	}

	together, err := issues.ListDescribedByIDs(ctx, scope, []uuid.UUID{first, uuid.New(), second})
	if err != nil || len(together) != 2 {
		t.Fatalf("read %d issues, %v, want 2", len(together), err)
	}

	for _, issue := range together {
		alone, err := issues.GetVisible(ctx, workspaceID, issue.ID, scope)
		if err != nil {
			t.Fatalf("GetVisible: %v", err)
		}

		if !reflect.DeepEqual(issue, alone) || (issue.ID == first && issue.Description != description) {
			t.Errorf("together %+v, alone %+v", issue, alone)
		}
	}
}

func TestChildrenAreListedWithoutTheirDescriptions(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_children")
	issues := &issueRepository{db: client}
	workspaceID := populatedWorkspace(t, client)
	parentID, childID, _ := pairOnOneTeam(t, client, workspaceID)
	scope := entity.TeamScope{WorkspaceID: workspaceID, AllTeams: true}
	ctx := context.Background()
	at := time.Now().UTC()
	description := "The header is lost."
	doc := entity.DocumentFromMarkdown(description)

	if _, err := issues.Update(ctx, childID, 1, entity.IssueChange{
		Description: &description, DescriptionDoc: &doc,
	}, nil, at); err != nil {
		t.Fatalf("describe the child: %v", err)
	}

	if _, err := issues.SetParent(ctx, childID, 2, &parentID, 2, at); err != nil {
		t.Fatalf("file the child: %v", err)
	}

	children, err := issues.ListChildren(ctx, workspaceID, parentID, scope)
	if err != nil || len(children) != 1 {
		t.Fatalf("read %d children, %v, want 1", len(children), err)
	}

	stored, err := issues.GetVisible(ctx, workspaceID, childID, scope)
	if err != nil {
		t.Fatalf("GetVisible: %v", err)
	}

	stored.Description, stored.DescriptionDoc = "", entity.NewDocument()

	if !reflect.DeepEqual(children[0], stored) {
		t.Errorf("listed %+v, want everything but the description of %+v", children[0], stored)
	}
}
