package webhook_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	"github.com/usenorn/norn/internal/repository/webhook"
)

func TestTheLogCarriesEachDeliverysLatestAttemptAndNoPayload(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_webhook_log")
	ctx := context.Background()
	workspaceID, webhookID := uuid.New(), uuid.New()

	if _, err := client.ExecContext(
		ctx, `INSERT INTO workspaces (id, slug, name) VALUES ($1, 'log', 'Log')`, workspaceID.String(),
	); err != nil {
		t.Fatalf("insert workspace: %v", err)
	}

	ownerID := uuid.New()

	if _, err := client.ExecContext(
		ctx,
		`INSERT INTO accounts (id, status, kind, email, display_name, timezone)
		 VALUES ($1, 'active', 'person', 'rae@example.com', 'Rae', 'UTC')`,
		ownerID.String(),
	); err != nil {
		t.Fatalf("insert account: %v", err)
	}

	if _, err := client.ExecContext(
		ctx,
		`INSERT INTO workspace_webhooks (id, workspace_id, owner_account_id, name, url, events, secret_sealed)
		 VALUES ($1, $2, $3, 'Relay', 'https://example.com', '{issue.created}', '\x00')`,
		webhookID.String(), workspaceID.String(), ownerID.String(),
	); err != nil {
		t.Fatalf("insert webhook: %v", err)
	}

	deliveries := webhook.NewDeliveries(client)
	tried, waiting := uuid.New(), uuid.New()

	for _, id := range []uuid.UUID{tried, waiting} {
		if err := deliveries.Queue(ctx, []entity.WebhookDelivery{{
			ID: id, WebhookID: webhookID, WorkspaceID: workspaceID,
			Event: entity.WebhookIssueCreated, Body: []byte(`{"title":"Ship it"}`),
		}}); err != nil {
			t.Fatalf("Queue: %v", err)
		}
	}

	startedAt := time.Now().UTC().Truncate(time.Second)

	for attempt, outcome := range []entity.WebhookAttemptOutcome{
		entity.WebhookAttemptTimedOut, entity.WebhookAttemptRejected,
	} {
		if err := deliveries.RecordAttempt(ctx, entity.WebhookAttempt{
			DeliveryID: tried, Attempt: attempt + 1, Outcome: outcome,
			StatusCode: 500 + attempt, ResponseExcerpt: "a long page",
			StartedAt: startedAt, FinishedAt: startedAt.Add(2 * time.Second),
		}); err != nil {
			t.Fatalf("RecordAttempt: %v", err)
		}
	}

	listed, err := deliveries.List(ctx, entity.WebhookDeliveryFilter{WebhookID: webhookID, Limit: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(listed) != 2 {
		t.Fatalf("listed %d deliveries, want 2", len(listed))
	}

	for _, delivery := range listed {
		if len(delivery.Body) != 0 {
			t.Errorf("the log read a payload nobody asked to see: %s", delivery.Body)
		}

		if delivery.ID == waiting {
			if delivery.LastAttempt != nil {
				t.Errorf("a delivery nobody tried reports attempt %+v", delivery.LastAttempt)
			}

			continue
		}

		last := delivery.LastAttempt
		if last == nil || last.Attempt != 2 || last.Outcome != entity.WebhookAttemptRejected ||
			last.StatusCode != 501 || last.ResponseExcerpt != "" || last.Elapsed() != 2*time.Second {
			t.Errorf("last attempt = %+v, want the second one without its excerpt", last)
		}
	}
}
