-- +goose Up
CREATE INDEX workspace_issues_updated_idx
    ON workspace_issues (workspace_id, updated_at DESC, id DESC);

CREATE INDEX workspace_issues_priority_idx
    ON workspace_issues (
        workspace_id,
        (array_position(ARRAY['urgent','high','medium','low','none'], priority)),
        id
    );

CREATE INDEX workspace_issues_due_soonest_idx
    ON workspace_issues (workspace_id, due_on ASC NULLS LAST, id ASC);

CREATE INDEX workspace_issues_due_latest_idx
    ON workspace_issues (workspace_id, due_on DESC NULLS LAST, id DESC);

CREATE INDEX workspace_issues_estimate_smallest_idx
    ON workspace_issues (workspace_id, estimate ASC NULLS LAST, id ASC);

CREATE INDEX workspace_issues_estimate_largest_idx
    ON workspace_issues (workspace_id, estimate DESC NULLS LAST, id DESC);

DROP INDEX workspace_issues_rank_idx;

CREATE INDEX workspace_issues_rank_idx
    ON workspace_issues (workspace_id, rank, id);

DROP INDEX workspace_issues_scope_page_idx;
DROP INDEX workspace_issues_due_idx;

-- +goose Down
DROP INDEX workspace_issues_rank_idx;

CREATE INDEX workspace_issues_rank_idx ON workspace_issues (workspace_id, rank);

CREATE INDEX workspace_issues_due_idx ON workspace_issues (due_on) WHERE due_on IS NOT NULL;

CREATE INDEX workspace_issues_scope_page_idx
    ON workspace_issues (workspace_id, status, created_at DESC, id DESC)
    INCLUDE (team_id);

DROP INDEX workspace_issues_estimate_largest_idx;
DROP INDEX workspace_issues_estimate_smallest_idx;
DROP INDEX workspace_issues_due_latest_idx;
DROP INDEX workspace_issues_due_soonest_idx;
DROP INDEX workspace_issues_priority_idx;
DROP INDEX workspace_issues_updated_idx;
