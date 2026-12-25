-- +goose Up
CREATE INDEX workspace_issues_state_rank_idx
    ON workspace_issues (workspace_id, state_id, rank, id)
    INCLUDE (team_id, status, triage_state);

CREATE INDEX workspace_issues_priority_rank_idx
    ON workspace_issues (workspace_id, priority, rank, id);

CREATE INDEX workspace_issues_assignee_rank_idx
    ON workspace_issues (workspace_id, assignee_account_id, rank, id);

CREATE INDEX workspace_issues_team_rank_idx
    ON workspace_issues (workspace_id, team_id, rank, id);

CREATE INDEX workspace_issues_project_rank_idx
    ON workspace_issues (workspace_id, project_id, rank, id);

CREATE INDEX workspace_issues_cycle_rank_idx
    ON workspace_issues (workspace_id, cycle_id, rank, id);

-- +goose Down
DROP INDEX workspace_issues_cycle_rank_idx;
DROP INDEX workspace_issues_project_rank_idx;
DROP INDEX workspace_issues_team_rank_idx;
DROP INDEX workspace_issues_assignee_rank_idx;
DROP INDEX workspace_issues_priority_rank_idx;
DROP INDEX workspace_issues_state_rank_idx;
