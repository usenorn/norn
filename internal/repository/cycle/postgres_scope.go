package cycle

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/repository"
)

const recordScopeChangeQuery = `
INSERT INTO workspace_cycle_scope_changes (
    id, cycle_id, issue_id, change, actor_account_id, changed_at
)
SELECT * FROM unnest($1::uuid[], $2::uuid[], $3::uuid[], $4::text[], $5::uuid[], $6::timestamptz[])`

const scopeChangesForCycleQuery = `
SELECT s.id,
       s.cycle_id,
       s.issue_id,
       s.change,
       coalesce(s.actor_account_id::text, ''),
       s.changed_at,
       i.reference_key || '-' || i.number::text,
       i.title
FROM workspace_cycle_scope_changes s
JOIN workspace_issues i ON i.id = s.issue_id
WHERE s.cycle_id = $1
  AND ($2::boolean IS TRUE OR i.team_id = ANY($3::uuid[]))
ORDER BY s.changed_at, s.id`

type scopeChangeRepository struct {
	db *postgres.Client
}

func NewScopeChange(db *postgres.Client) repository.CycleScopeChange {
	return &scopeChangeRepository{db: db}
}

func (r *scopeChangeRepository) Record(ctx context.Context, change entity.CycleScopeChange) error {
	return r.RecordAll(ctx, []entity.CycleScopeChange{change})
}

func (r *scopeChangeRepository) RecordAll(ctx context.Context, changes []entity.CycleScopeChange) error {
	if len(changes) == 0 {
		return nil
	}

	var (
		ids     = make([]string, 0, len(changes))
		cycles  = make([]string, 0, len(changes))
		issues  = make([]string, 0, len(changes))
		kinds   = make([]string, 0, len(changes))
		actors  = make([]*string, 0, len(changes))
		changed = make([]time.Time, 0, len(changes))
	)

	for _, change := range changes {
		if change.ID == uuid.Nil {
			change.ID = uuid.New()
		}

		if change.ChangedAt.IsZero() {
			change.ChangedAt = time.Now().UTC()
		}

		var actor *string

		if change.ActorAccountID != uuid.Nil {
			id := change.ActorAccountID.String()
			actor = &id
		}

		ids = append(ids, change.ID.String())
		cycles = append(cycles, change.CycleID.String())
		issues = append(issues, change.IssueID.String())
		kinds = append(kinds, string(change.Change))
		actors = append(actors, actor)
		changed = append(changed, change.ChangedAt)
	}

	if _, err := r.db.Querier(ctx).ExecContext(
		ctx, recordScopeChangeQuery, ids, cycles, issues, kinds, actors, changed,
	); err != nil {
		return fmt.Errorf("record cycle scope changes: %w", err)
	}

	return nil
}

func (r *scopeChangeRepository) ListByCycleID(
	ctx context.Context,
	cycleID uuid.UUID,
	scope entity.TeamScope,
) ([]entity.CycleScopeChange, error) {
	rows, err := r.db.Querier(ctx).QueryContext(
		ctx,
		scopeChangesForCycleQuery,
		cycleID.String(),
		scope.AllTeams,
		teamIDs(scope),
	)
	if err != nil {
		return nil, fmt.Errorf("list cycle scope changes: %w", err)
	}

	defer func() { _ = rows.Close() }()

	changes := make([]entity.CycleScopeChange, 0)

	for rows.Next() {
		var (
			change  entity.CycleScopeChange
			id      string
			cycle   string
			issue   string
			kind    string
			actorID string
		)

		if err := rows.Scan(
			&id,
			&cycle,
			&issue,
			&kind,
			&actorID,
			&change.ChangedAt,
			&change.IssueReference,
			&change.IssueTitle,
		); err != nil {
			return nil, fmt.Errorf("scan cycle scope change: %w", err)
		}

		change.Change = entity.CycleScopeChangeKind(kind)

		parsed, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("parse scope change id: %w", err)
		}

		change.ID = parsed

		if change.CycleID, err = uuid.Parse(cycle); err != nil {
			return nil, fmt.Errorf("parse scope change cycle id: %w", err)
		}

		if change.IssueID, err = uuid.Parse(issue); err != nil {
			return nil, fmt.Errorf("parse scope change issue id: %w", err)
		}

		if actorID != "" {
			if change.ActorAccountID, err = uuid.Parse(actorID); err != nil {
				return nil, fmt.Errorf("parse scope change actor id: %w", err)
			}
		}

		changes = append(changes, change)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cycle scope changes: %w", err)
	}

	return changes, nil
}
