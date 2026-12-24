package webhook_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	"github.com/usenorn/norn/internal/repository/webhook"
)

func TestAnEventIsKeptOnlyForAnEnabledWebhookThatAskedForIt(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_webhook_outbox")
	ctx := context.Background()
	workspaceID, ownerID := uuid.New(), uuid.New()

	for _, fixture := range []struct {
		query string
		args  []any
	}{
		{"INSERT INTO workspaces (id, slug, name) VALUES ($1, 'log', 'Log')", []any{workspaceID.String()}},
		{`INSERT INTO accounts (id, status, kind, email, display_name, timezone)
		  VALUES ($1, 'active', 'person', 'rae@example.com', 'Rae', 'UTC')`, []any{ownerID.String()}},
		{`INSERT INTO workspace_webhooks
		      (workspace_id, owner_account_id, name, url, events, secret_sealed, enabled, disabled_reason)
		  VALUES ($1, $2, 'Relay', 'https://example.com', '{issue.created}', '\x00', true, ''),
		         ($1, $2, 'Off', 'https://example.com', '{comment.posted}', '\x00', false, 'turned off')`,
			[]any{workspaceID.String(), ownerID.String()}},
	} {
		if _, err := client.ExecContext(ctx, fixture.query, fixture.args...); err != nil {
			t.Fatalf("write the fixture: %v", err)
		}
	}

	outbox := webhook.NewOutbox(client)

	for event, want := range map[entity.WebhookEvent]bool{
		entity.WebhookIssueCreated:  true,
		entity.WebhookIssueUpdated:  false,
		entity.WebhookCommentPosted: false,
	} {
		kept, err := outbox.Record(ctx, entity.WebhookOutboxEntry{
			WorkspaceID: workspaceID, Event: event, SubjectKind: "issue", SubjectID: uuid.New(),
			ActorKind: entity.ActorKindUser, Body: []byte(`{}`),
		})
		if err != nil {
			t.Fatalf("Record %s: %v", event, err)
		}

		if kept != want {
			t.Errorf("%s kept = %t, want %t", event, kept, want)
		}
	}

	pending, err := outbox.ClaimPending(ctx, 10)
	if err != nil || len(pending) != 1 || pending[0].Event != entity.WebhookIssueCreated {
		t.Errorf("pending = %+v, %v, want the one awaited event", pending, err)
	}
}
