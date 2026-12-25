-- +goose Up
CREATE INDEX workspace_activity_state_changes_idx
    ON workspace_activity (issue_id, created_at)
    INCLUDE (kind, from_state_category, to_state_category)
    WHERE kind IN ('state_changed', 'state_reclassified');

-- +goose Down
DROP INDEX workspace_activity_state_changes_idx;
