package issuecomment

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

type thread struct {
	workspaceID uuid.UUID
	issueID     uuid.UUID
	teamID      uuid.UUID
	rae         uuid.UUID
	noor        uuid.UUID
}

func layThread(t *testing.T, client *postgres.Client) thread {
	t.Helper()

	laid := thread{
		workspaceID: uuid.New(), issueID: uuid.New(), teamID: uuid.New(), rae: uuid.New(), noor: uuid.New(),
	}
	stateID := uuid.New()

	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO accounts (id, status, kind, email, display_name, timezone)
VALUES ($1, 'active', 'person', 'rae@example.test', 'Rae', 'UTC'),
       ($2, 'active', 'person', 'noor@example.test', 'Noor', 'UTC')`, []any{laid.rae, laid.noor}},
		{"INSERT INTO workspaces (id, slug, name) VALUES ($1, 'northwind', 'Northwind')", []any{laid.workspaceID}},
		{`INSERT INTO workspace_memberships (workspace_id, account_id, role, source)
VALUES ($1, $2, 'member', 'manual'), ($1, $3, 'member', 'manual')`, []any{laid.workspaceID, laid.rae, laid.noor}},
		{"INSERT INTO workspace_teams (id, workspace_id, key, name) VALUES ($1, $2, 'ENG', 'Engineering')",
			[]any{laid.teamID, laid.workspaceID}},
		{`INSERT INTO workspace_workflow_states (id, workspace_id, team_id, name, category, position)
VALUES ($1, $2, $3, 'Todo', 'not_started', 1)`, []any{stateID, laid.workspaceID, laid.teamID}},
		{`INSERT INTO workspace_issues (id, workspace_id, team_id, number, title, state_id, reference_key, rank)
VALUES ($1, $2, $3, 1, 'Uploads fail', $4, 'ENG', 'n')`,
			[]any{laid.issueID, laid.workspaceID, laid.teamID, stateID}},
	} {
		if _, err := client.ExecContext(context.Background(), statement.query, statement.args...); err != nil {
			t.Fatalf("lay the thread: %v", err)
		}
	}

	return laid
}

func (l thread) say(body string) entity.IssueComment {
	return entity.IssueComment{
		WorkspaceID: l.workspaceID, IssueID: l.issueID, AuthorAccountID: l.rae, Body: body,
	}
}

func TestEveryMentionInABatchIsHeldOnceBesideTheReactions(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_comment")
	comments := New(client)
	laid := layThread(t, client)
	ctx := context.Background()

	posted, err := comments.Create(ctx, laid.say("who owns this?"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	noor := entity.CommentMention{Kind: entity.MentionKindAccount, AccountID: laid.noor, Name: "Noor", Visible: false}
	rae := entity.CommentMention{Kind: entity.MentionKindAccount, AccountID: laid.rae, Name: "Rae", Visible: true}
	team := entity.CommentMention{Kind: entity.MentionKindTeam, TeamID: laid.teamID, Name: "Engineering", Visible: true}

	if err := comments.RecordMentions(ctx, posted.ID, []entity.CommentMention{rae, team, noor, rae}); err != nil {
		t.Fatalf("record mentions: %v", err)
	}

	for _, reacted := range []struct {
		accountID uuid.UUID
		reaction  entity.CommentReaction
	}{
		{laid.noor, entity.CommentReactionUp},
		{laid.rae, entity.CommentReactionUp},
		{laid.rae, entity.CommentReactionHeart},
		{laid.noor, entity.CommentReactionUp},
	} {
		if err := comments.React(ctx, posted.ID, reacted.accountID, reacted.reaction); err != nil {
			t.Fatalf("react: %v", err)
		}
	}

	quiet, err := comments.Create(ctx, laid.say("nobody named here"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	mentions := []entity.CommentMention{team, noor, rae}
	reactions := []entity.CommentReactionTally{
		{Reaction: entity.CommentReactionHeart, Accounts: []uuid.UUID{laid.rae}},
		{Reaction: entity.CommentReactionUp, Accounts: []uuid.UUID{laid.noor, laid.rae}},
	}

	listed, err := comments.ListThread(ctx, laid.issueID, entity.CommentPage{Limit: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}

	if len(listed) != 2 || listed[1].ID != quiet.ID {
		t.Fatalf("listed %d comments, want the two in the order they were written", len(listed))
	}

	if !reflect.DeepEqual(listed[0].Mentions, mentions) {
		t.Errorf("mentions = %+v, want %+v", listed[0].Mentions, mentions)
	}

	if !reflect.DeepEqual(listed[0].Reactions, reactions) {
		t.Errorf("reactions = %+v, want %+v", listed[0].Reactions, reactions)
	}

	if len(listed[1].Mentions)+len(listed[1].Reactions) != 0 {
		t.Errorf("a quiet comment carries %+v and %+v", listed[1].Mentions, listed[1].Reactions)
	}

	brief, err := comments.GetBrief(ctx, laid.workspaceID, posted.ID)
	if err != nil {
		t.Fatalf("read briefly: %v", err)
	}

	if brief.Body != posted.Body || brief.IssueID != laid.issueID || brief.Mentions != nil || brief.Reactions != nil {
		t.Errorf("read briefly as %+v", brief)
	}
}

func TestAnEditAnswersWithTheCommentAsItIsNowStored(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_comment")
	comments := New(client)
	laid := layThread(t, client)
	ctx := context.Background()

	posted, err := comments.Create(ctx, laid.say("it fails"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := comments.React(ctx, posted.ID, laid.noor, entity.CommentReactionEyes); err != nil {
		t.Fatalf("react: %v", err)
	}

	edited, err := comments.Edit(
		ctx, posted.ID, "it fails twice", entity.DocumentFromMarkdown("it fails twice"), time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	stored, err := comments.GetByID(ctx, laid.workspaceID, posted.ID)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}

	if !reflect.DeepEqual(edited, stored) {
		t.Errorf("the edit answered\n%+v\nbut the comment reads\n%+v", edited, stored)
	}

	if edited.Body != "it fails twice" || edited.EditedAt == nil || len(edited.Reactions) != 1 {
		t.Errorf("edited = %+v", edited)
	}

	if err := comments.Tombstone(ctx, posted.ID, time.Now().UTC()); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if _, err := comments.Edit(
		ctx, posted.ID, "back again", entity.Document{}, time.Now().UTC(),
	); !errors.Is(err, entity.ErrIssueCommentNotFound) {
		t.Errorf("editing a deleted comment returned %v, want %v", err, entity.ErrIssueCommentNotFound)
	}
}
