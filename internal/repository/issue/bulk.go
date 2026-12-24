package issue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/repository"
)

const updateIssuesQuery = `
UPDATE workspace_issues i
SET state_id            = coalesce($3::uuid, i.state_id),
    priority            = coalesce($4, i.priority),
    assignee_account_id = CASE WHEN $5::boolean THEN NULL
                               ELSE coalesce($6::uuid, i.assignee_account_id) END,
    cycle_id            = CASE WHEN $7::boolean THEN NULL
                               ELSE coalesce($8::uuid, i.cycle_id) END,
    state_entered_at    = coalesce(changed.state_entered_at, i.state_entered_at),
    completed_at        = CASE WHEN changed.state_entered_at IS NULL THEN i.completed_at
                               ELSE changed.completed_at END,
    version             = i.version + 1,
    field_versions      = i.field_versions || (
        SELECT jsonb_object_agg(field, i.version + 1)
        FROM jsonb_array_elements_text($9::jsonb) AS field
    ),
    updated_at          = $10
FROM unnest($1::uuid[], $2::integer[], $11::timestamptz[], $12::timestamptz[])
    AS changed (id, version, state_entered_at, completed_at)
WHERE i.id = changed.id AND i.version = changed.version
RETURNING i.id::text`

const setIssueStatusesQuery = `
UPDATE workspace_issues i
SET status                = changed.status,
    archived_at           = changed.archived_at,
    deletion_requested_at = changed.deletion_requested_at,
    purge_after           = changed.purge_after,
    version               = i.version + 1,
    field_versions        = i.field_versions || jsonb_build_object('status', i.version + 1),
    updated_at            = $7
FROM unnest($1::uuid[], $2::integer[], $3::text[], $4::timestamptz[], $5::timestamptz[], $6::timestamptz[])
    AS changed (id, version, status, archived_at, deletion_requested_at, purge_after)
WHERE i.id = changed.id AND i.version = changed.version
RETURNING i.id::text`

const stampLabelsAllQuery = `
UPDATE workspace_issues i
SET version        = i.version + 1,
    field_versions = i.field_versions || jsonb_build_object('labels', i.version + 1),
    updated_at     = $3
FROM unnest($1::uuid[], $2::integer[]) AS changed (id, version)
WHERE i.id = changed.id AND i.version = changed.version
RETURNING i.id::text`

const childrenOfQuery = `
SELECT` + issueColumns + issueJoins + `
WHERE i.parent_issue_id = ANY($1::uuid[])
  AND i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))
ORDER BY i.created_at, i.id`

func (r *issueRepository) UpdateAll(
	ctx context.Context,
	updates []repository.IssueUpdate,
	change repository.IssueSharedChange,
	changedAt time.Time,
) ([]uuid.UUID, error) {
	if len(updates) == 0 {
		return nil, nil
	}

	fields, err := json.Marshal(entity.IssueChange{
		StateID:       change.StateID,
		Priority:      change.Priority,
		Assignee:      change.Assignee,
		ClearAssignee: change.ClearAssignee,
		CycleID:       change.CycleID,
		ClearCycle:    change.ClearCycle,
	}.Touched())
	if err != nil {
		return nil, fmt.Errorf("encode changed issue fields: %w", err)
	}

	var (
		ids       = make([]string, 0, len(updates))
		versions  = make([]int, 0, len(updates))
		entered   = make([]*time.Time, 0, len(updates))
		completed = make([]*time.Time, 0, len(updates))
	)

	for _, update := range updates {
		ids = append(ids, update.IssueID.String())
		versions = append(versions, update.Version)

		if update.Timestamps == nil {
			entered = append(entered, nil)
			completed = append(completed, nil)

			continue
		}

		entered = append(entered, &update.Timestamps.StateEnteredAt)
		completed = append(completed, update.Timestamps.CompletedAt)
	}

	var priority any
	if change.Priority != nil {
		priority = string(*change.Priority)
	}

	return r.changed(
		ctx, "update issues", updateIssuesQuery,
		ids, versions,
		optionalPointer(change.StateID),
		priority,
		change.ClearAssignee, optionalPointer(change.Assignee),
		change.ClearCycle, optionalPointer(change.CycleID),
		string(fields), changedAt,
		entered, completed,
	)
}

func (r *issueRepository) SetStatusAll(
	ctx context.Context,
	updates []repository.IssueStatusUpdate,
	changedAt time.Time,
) ([]uuid.UUID, error) {
	if len(updates) == 0 {
		return nil, nil
	}

	var (
		ids       = make([]string, 0, len(updates))
		versions  = make([]int, 0, len(updates))
		statuses  = make([]string, 0, len(updates))
		archived  = make([]*time.Time, 0, len(updates))
		requested = make([]*time.Time, 0, len(updates))
		purge     = make([]*time.Time, 0, len(updates))
	)

	for _, update := range updates {
		ids = append(ids, update.IssueID.String())
		versions = append(versions, update.Version)
		statuses = append(statuses, string(update.Lifecycle.Status))
		archived = append(archived, update.Lifecycle.ArchivedAt)
		requested = append(requested, update.Lifecycle.DeletionRequestedAt)
		purge = append(purge, update.Lifecycle.PurgeAfter)
	}

	return r.changed(
		ctx, "set issue statuses", setIssueStatusesQuery,
		ids, versions, statuses, archived, requested, purge, changedAt,
	)
}

func (r *issueRepository) StampLabelsAll(
	ctx context.Context,
	stamped []repository.IssueVersion,
	changedAt time.Time,
) ([]uuid.UUID, error) {
	if len(stamped) == 0 {
		return nil, nil
	}

	ids := make([]string, 0, len(stamped))
	versions := make([]int, 0, len(stamped))

	for _, issue := range stamped {
		ids = append(ids, issue.IssueID.String())
		versions = append(versions, issue.Version)
	}

	return r.changed(ctx, "stamp labels on issues", stampLabelsAllQuery, ids, versions, changedAt)
}

func (r *issueRepository) ListChildrenOf(
	ctx context.Context,
	workspaceID uuid.UUID,
	parentIDs []uuid.UUID,
	scope entity.TeamScope,
) ([]entity.Issue, error) {
	if len(parentIDs) == 0 {
		return nil, nil
	}

	parents := make([]string, 0, len(parentIDs))
	for _, parentID := range parentIDs {
		parents = append(parents, parentID.String())
	}

	rows, err := r.db.Querier(ctx).QueryContext(
		ctx, childrenOfQuery, parents, workspaceID.String(), scope.AllTeams, teamIDs(scope),
	)
	if err != nil {
		return nil, fmt.Errorf("list children of issues: %w", err)
	}

	defer func() { _ = rows.Close() }()

	var children []entity.Issue

	for rows.Next() {
		child, err := scanIssue(rows)
		if err != nil {
			return nil, fmt.Errorf("scan child issue: %w", err)
		}

		children = append(children, child)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read children of issues: %w", err)
	}

	return children, nil
}

func (r *issueRepository) changed(
	ctx context.Context,
	action, statement string,
	args ...any,
) ([]uuid.UUID, error) {
	rows, err := r.db.Querier(ctx).QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}

	defer func() { _ = rows.Close() }()

	var changed []uuid.UUID

	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan %s: %w", action, err)
		}

		changed = append(changed, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", action, err)
	}

	return changed, nil
}

func optionalPointer(id *uuid.UUID) any {
	if id == nil {
		return nil
	}

	return id.String()
}
