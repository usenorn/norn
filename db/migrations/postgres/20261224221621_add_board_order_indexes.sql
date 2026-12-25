-- +goose Up
CREATE INDEX workspace_issues_state_priority_idx
    ON workspace_issues (
        workspace_id, state_id,
        array_position(ARRAY['urgent', 'high', 'medium', 'low', 'none'], priority),
        created_at DESC, id
    )
    INCLUDE (team_id, status, triage_state);

CREATE INDEX workspace_issues_state_due_idx
    ON workspace_issues (workspace_id, state_id, due_on, created_at DESC, id)
    INCLUDE (team_id, status, triage_state);

CREATE INDEX workspace_issues_assignee_priority_idx
    ON workspace_issues (
        workspace_id, assignee_account_id,
        array_position(ARRAY['urgent', 'high', 'medium', 'low', 'none'], priority),
        created_at DESC, id
    )
    INCLUDE (team_id, status, triage_state);

CREATE INDEX workspace_issues_assignee_due_idx
    ON workspace_issues (workspace_id, assignee_account_id, due_on, created_at DESC, id)
    INCLUDE (team_id, status, triage_state);

-- +goose Down
DROP INDEX workspace_issues_assignee_due_idx;
DROP INDEX workspace_issues_assignee_priority_idx;
DROP INDEX workspace_issues_state_due_idx;
DROP INDEX workspace_issues_state_priority_idx;
