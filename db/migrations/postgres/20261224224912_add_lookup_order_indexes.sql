-- +goose Up
CREATE INDEX api_tokens_owner_idx
    ON api_tokens (account_id, created_at DESC, id DESC);

CREATE INDEX audit_events_workspace_action_idx
    ON audit_events (workspace_id, action, occurred_at DESC, id DESC) WHERE workspace_id IS NOT NULL;

CREATE INDEX audit_events_workspace_resource_idx
    ON audit_events (workspace_id, resource_id, occurred_at DESC, id DESC) WHERE resource_id IS NOT NULL;

DROP INDEX audit_events_workspace_idx;
CREATE INDEX audit_events_workspace_idx
    ON audit_events (workspace_id, occurred_at DESC, id DESC) WHERE workspace_id IS NOT NULL;

DROP INDEX audit_events_instance_idx;
CREATE INDEX audit_events_instance_idx
    ON audit_events (occurred_at DESC, id DESC);

DROP INDEX audit_events_actor_idx;
CREATE INDEX audit_events_actor_idx
    ON audit_events (actor_account_id, occurred_at DESC, id DESC) WHERE actor_account_id IS NOT NULL;

DROP INDEX directory_sync_runs_workspace_idx;
CREATE INDEX directory_sync_runs_workspace_idx
    ON directory_sync_runs (workspace_id, started_at DESC, id DESC);

DROP INDEX webhook_deliveries_webhook_idx;
CREATE INDEX webhook_deliveries_webhook_idx
    ON webhook_deliveries (webhook_id, created_at DESC, id DESC);

DROP INDEX workspace_import_runs_workspace_idx;
CREATE INDEX workspace_import_runs_workspace_idx
    ON workspace_import_runs (workspace_id, created_at DESC, id DESC);

DROP INDEX workspace_activity_actor_idx;
CREATE INDEX workspace_activity_actor_idx
    ON workspace_activity (workspace_id, actor_account_id, created_at DESC, id DESC) WHERE actor_account_id IS NOT NULL;

CREATE INDEX workspace_executions_workspace_idx
    ON workspace_executions (workspace_id, finished_at DESC NULLS LAST, queued_at DESC, id DESC);

CREATE INDEX workspace_issue_questions_waiting_idx
    ON workspace_issue_questions (workspace_id, created_at, id) WHERE state = 'asked';

CREATE INDEX workspace_cycles_workspace_idx
    ON workspace_cycles (workspace_id, starts_on, number);

CREATE INDEX workspace_labels_workspace_idx
    ON workspace_labels (workspace_id, lower(name), id);

CREATE INDEX workspace_bulk_action_outcomes_order_idx
    ON workspace_bulk_action_outcomes (bulk_action_id, created_at, issue_id);

-- +goose Down
DROP INDEX workspace_bulk_action_outcomes_order_idx;

DROP INDEX workspace_labels_workspace_idx;

DROP INDEX workspace_cycles_workspace_idx;

DROP INDEX workspace_issue_questions_waiting_idx;

DROP INDEX workspace_executions_workspace_idx;

DROP INDEX workspace_activity_actor_idx;
CREATE INDEX workspace_activity_actor_idx
    ON workspace_activity (workspace_id, actor_account_id, created_at DESC, id) WHERE actor_account_id IS NOT NULL;

DROP INDEX workspace_import_runs_workspace_idx;
CREATE INDEX workspace_import_runs_workspace_idx
    ON workspace_import_runs (workspace_id, created_at DESC, id);

DROP INDEX webhook_deliveries_webhook_idx;
CREATE INDEX webhook_deliveries_webhook_idx
    ON webhook_deliveries (webhook_id, created_at DESC, id);

DROP INDEX directory_sync_runs_workspace_idx;
CREATE INDEX directory_sync_runs_workspace_idx
    ON directory_sync_runs (workspace_id, started_at DESC, id);

DROP INDEX audit_events_actor_idx;
CREATE INDEX audit_events_actor_idx
    ON audit_events (actor_account_id, occurred_at DESC) WHERE actor_account_id IS NOT NULL;

DROP INDEX audit_events_instance_idx;
CREATE INDEX audit_events_instance_idx
    ON audit_events (occurred_at DESC, id);

DROP INDEX audit_events_workspace_idx;
CREATE INDEX audit_events_workspace_idx
    ON audit_events (workspace_id, occurred_at DESC, id) WHERE workspace_id IS NOT NULL;

DROP INDEX audit_events_workspace_resource_idx;

DROP INDEX audit_events_workspace_action_idx;

DROP INDEX api_tokens_owner_idx;
