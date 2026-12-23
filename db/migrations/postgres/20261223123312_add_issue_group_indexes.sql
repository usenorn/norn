-- +goose Up
CREATE INDEX workspace_issues_state_page_idx
    ON workspace_issues (workspace_id, state_id, created_at DESC, id DESC);

CREATE INDEX workspace_issues_priority_page_idx
    ON workspace_issues (workspace_id, priority, created_at DESC, id DESC);

CREATE INDEX workspace_issues_assignee_page_idx
    ON workspace_issues (workspace_id, assignee_account_id, created_at DESC, id DESC);

CREATE INDEX workspace_issues_team_page_idx
    ON workspace_issues (workspace_id, team_id, created_at DESC, id DESC);

CREATE INDEX workspace_issues_project_page_idx
    ON workspace_issues (workspace_id, project_id, created_at DESC, id DESC);

CREATE INDEX workspace_issues_cycle_page_idx
    ON workspace_issues (workspace_id, cycle_id, created_at DESC, id DESC);

-- +goose Down
DROP INDEX workspace_issues_cycle_page_idx;
DROP INDEX workspace_issues_project_page_idx;
DROP INDEX workspace_issues_team_page_idx;
DROP INDEX workspace_issues_assignee_page_idx;
DROP INDEX workspace_issues_priority_page_idx;
DROP INDEX workspace_issues_state_page_idx;
