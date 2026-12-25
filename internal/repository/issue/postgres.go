package issue

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/repository"
)

const issueColumns = `
       i.id,
       i.workspace_id,
       i.team_id,
       i.number,
       i.title,
       i.version,
       i.field_versions,
       i.description,
       coalesce(i.description_doc::text, ''),
       i.priority,
       coalesce(i.assignee_account_id::text, ''),
       coalesce(i.estimate, 0),
       coalesce(to_char(i.due_on, 'YYYY-MM-DD'), ''),
       i.state_entered_at,
       i.completed_at,
       i.status,
       i.archived_at,
       coalesce(i.parent_issue_id::text, ''),
       coalesce(p.reference_key || '-' || p.number::text, ''),
       i.depth,
       coalesce(i.cycle_id::text, ''),
       coalesce(c.number, 0),
       coalesce(i.project_id::text, ''),
       coalesce(pr.name, ''),
       coalesce(pr.slug, ''),
       coalesce(i.created_by_account_id::text, ''),
       coalesce(i.triage_state, ''),
       coalesce(i.triage_source, ''),
       coalesce(i.triage_decided_by_account_id::text, ''),
       coalesce(td.display_name, ''),
       i.triage_decided_at,
       i.scm_automation_suppressed,
       i.created_at,
       i.updated_at,
       t.key,
       i.reference_key,
       s.id,
       s.name,
       s.category,
       s.position,
       i.rank`

const briefIssueColumns = `
       i.id,
       i.workspace_id,
       i.team_id,
       i.number,
       i.title,
       i.version,
       i.field_versions,
       '',
       '',
       i.priority,
       coalesce(i.assignee_account_id::text, ''),
       coalesce(i.estimate, 0),
       coalesce(to_char(i.due_on, 'YYYY-MM-DD'), ''),
       i.state_entered_at,
       i.completed_at,
       i.status,
       i.archived_at,
       coalesce(i.parent_issue_id::text, ''),
       coalesce(p.reference_key || '-' || p.number::text, ''),
       i.depth,
       coalesce(i.cycle_id::text, ''),
       coalesce(c.number, 0),
       coalesce(i.project_id::text, ''),
       coalesce(pr.name, ''),
       coalesce(pr.slug, ''),
       coalesce(i.created_by_account_id::text, ''),
       coalesce(i.triage_state, ''),
       coalesce(i.triage_source, ''),
       coalesce(i.triage_decided_by_account_id::text, ''),
       coalesce(td.display_name, ''),
       i.triage_decided_at,
       i.scm_automation_suppressed,
       i.created_at,
       i.updated_at,
       t.key,
       i.reference_key,
       s.id,
       s.name,
       s.category,
       s.position,
       i.rank`

const issueJoins = `
FROM workspace_issues i` + besideIssue

const besideIssue = `
JOIN workspace_teams t ON t.id = i.team_id
JOIN workspace_workflow_states s ON s.id = i.state_id AND s.team_id = i.team_id
LEFT JOIN workspace_issues p ON p.id = i.parent_issue_id
LEFT JOIN workspace_cycles c ON c.id = i.cycle_id
LEFT JOIN workspace_projects pr ON pr.id = i.project_id
LEFT JOIN accounts td ON td.id = i.triage_decided_by_account_id`

const visibleIssueQuery = `
SELECT` + issueColumns + issueJoins + `
WHERE i.id = $1
  AND i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))`

const visibleBriefIssueQuery = `
SELECT` + briefIssueColumns + issueJoins + `
WHERE i.id = $1
  AND i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))`

const visibleIssueExistsQuery = `
SELECT EXISTS (
    SELECT 1
    FROM workspace_issues i
    WHERE i.id = $1
      AND i.workspace_id = $2
      AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))
)`

const issueByReferenceQuery = `
SELECT` + issueColumns + issueJoins + `
WHERE i.workspace_id = $1
  AND i.reference_key = $2
  AND i.number = $3
  AND ($4::boolean IS TRUE OR i.team_id = ANY($5::uuid[]))`

const issuesByNumberQuery = `
SELECT` + issueColumns + issueJoins + `
WHERE i.workspace_id = $1
  AND i.number = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))
ORDER BY i.updated_at DESC, i.id DESC
LIMIT $5`

const insertIssueQuery = `
WITH allocated AS (
    INSERT INTO workspace_issue_numbers (team_id, next_number)
    VALUES ($3, 2)
    ON CONFLICT (team_id) DO UPDATE
        SET next_number = workspace_issue_numbers.next_number + 1
    RETURNING next_number - 1 AS number
), inserted AS (
    INSERT INTO workspace_issues (
        id, workspace_id, team_id, reference_key, number, title, state_id,
        created_by_account_id, description, description_doc, priority, assignee_account_id,
        estimate, due_on, cycle_id, project_id, triage_state, triage_source, rank,
        created_at, updated_at
    )
    SELECT $1, $2, $3, t.key, allocated.number, $4, $5, $6,
           $8, $19::jsonb, $9, nullif($10, '')::uuid, nullif($11, 0), nullif($12, '')::date,
           nullif($17, '')::uuid, nullif($15, '')::uuid, nullif($13, ''), nullif($14, ''), $18,
           $7, $16
    FROM allocated
    JOIN workspace_teams t ON t.id = $3
    RETURNING id, workspace_id, team_id, reference_key, number, title, state_id,
              version, field_versions, description, description_doc, priority, assignee_account_id,
              estimate, due_on, state_entered_at, completed_at,
              status, archived_at,
              parent_issue_id, depth, cycle_id, project_id,
              created_by_account_id, triage_state, triage_source,
              triage_decided_by_account_id, triage_decided_at, scm_automation_suppressed,
              created_at, updated_at, rank
)
SELECT` + issueColumns + `
FROM inserted i
JOIN workspace_teams t ON t.id = i.team_id
JOIN workspace_workflow_states s ON s.id = i.state_id AND s.team_id = i.team_id
LEFT JOIN workspace_issues p ON p.id = i.parent_issue_id
LEFT JOIN workspace_cycles c ON c.id = i.cycle_id
LEFT JOIN workspace_projects pr ON pr.id = i.project_id
LEFT JOIN accounts td ON td.id = i.triage_decided_by_account_id`

const visibleIssuesByIDsQuery = `
SELECT` + briefIssueColumns + issueJoins + visibleByIDs

const describedIssuesByIDsQuery = `
SELECT` + issueColumns + issueJoins + visibleByIDs

const visibleByIDs = `
WHERE i.id = ANY($1::uuid[])
  AND i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))
ORDER BY i.id`

const cycleOfIssueQuery = `
SELECT coalesce(i.cycle_id::text, '')
FROM workspace_issues i
WHERE i.id = $1
  AND i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))`

const cyclesOfIssuesQuery = `
SELECT i.id, coalesce(i.cycle_id::text, '')
FROM workspace_issues i
WHERE i.id = ANY($1::uuid[])
  AND i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))`

const lockIssuesByIDsQuery = `
SELECT` + issueColumns + issueJoins + `
WHERE i.id = ANY($1::uuid[])
  AND i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))
ORDER BY i.id
FOR UPDATE OF i`

const lockIssuesByCycleQuery = `
SELECT` + issueColumns + issueJoins + `
WHERE i.cycle_id = $1
  AND i.triage_state IS DISTINCT FROM 'waiting'
ORDER BY i.id
FOR UPDATE OF i`

const issuesByStateQuery = `
SELECT` + issueColumns + issueJoins + `
WHERE i.state_id = $1
ORDER BY i.id`

const lockIssueQuery = `
SELECT` + issueColumns + issueJoins + `
WHERE i.id = $1
  AND i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))
FOR UPDATE OF i`

const updateIssueQuery = `
    UPDATE workspace_issues
    SET version        = version + 1,
        field_versions = field_versions || $3::jsonb,
        updated_at     = $4%s
    WHERE id = $1 AND version = $2`

const ranksOfIssuesQuery = `
SELECT i.id, i.rank
FROM workspace_issues i
WHERE i.id = ANY($1::uuid[])
  AND i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))`

const lowestRankQuery = `
SELECT coalesce(min(rank), '')
FROM workspace_issues
WHERE workspace_id = $1`

const dropTeamScopedLabelsQuery = `
DELETE FROM workspace_issue_labels
WHERE issue_id = $1 AND label_team_id IS NOT NULL`

var moveIssueTeamQuery = answeringIssue(`
    UPDATE workspace_issues
    SET team_id          = $3,
        state_id         = $4,
        cycle_id         = NULL,
        state_entered_at = $5,
        completed_at     = $6,
        version          = version + 1,
        field_versions   = field_versions || $7::jsonb,
        updated_at       = $8
    WHERE id = $1 AND version = $2`)

const moveIssuesToCycleQuery = `
UPDATE workspace_issues
SET cycle_id       = $2::uuid,
    version        = version + 1,
    field_versions = field_versions || jsonb_build_object('cycle', version + 1),
    updated_at     = $3
WHERE id = ANY($1::uuid[])
  AND cycle_id IS NOT DISTINCT FROM $4::uuid`

const reassignStateQuery = `
UPDATE workspace_issues i
SET state_id         = $2,
    state_entered_at = CASE WHEN src.category = dst.category
                            THEN i.state_entered_at ELSE $3 END,
    completed_at     = CASE
                           WHEN dst.category <> 'complete' THEN NULL
                           WHEN src.category = 'complete'  THEN i.completed_at
                           ELSE $3
                       END,
    version          = i.version + 1,
    field_versions   = i.field_versions || jsonb_build_object('state', i.version + 1),
    updated_at       = $3
FROM workspace_workflow_states src, workspace_workflow_states dst
WHERE i.state_id = $1 AND src.id = $1 AND dst.id = $2`

var setIssueStatusQuery = answeringIssue(`
    UPDATE workspace_issues
    SET status                = $3,
        archived_at           = $4,
        deletion_requested_at = $5,
        purge_after           = $6,
        version               = version + 1,
        field_versions        = field_versions || jsonb_build_object('status', version + 1),
        updated_at            = $7
    WHERE id = $1 AND version = $2`)

const rerootChildrenQuery = `
WITH RECURSIVE subtree AS (
    SELECT id, 1 AS depth
    FROM workspace_issues
    WHERE parent_issue_id = $1
      AND EXISTS (
          SELECT 1 FROM workspace_issues due
          WHERE due.id = $1 AND due.status = 'pending_deletion' AND due.purge_after <= $2
      )
    UNION ALL
    SELECT i.id, s.depth + 1
    FROM workspace_issues i
    JOIN subtree s ON i.parent_issue_id = s.id
    WHERE s.depth < $3
)
UPDATE workspace_issues i
SET parent_issue_id = CASE WHEN i.parent_issue_id = $1 THEN NULL ELSE i.parent_issue_id END,
    depth           = s.depth,
    updated_at      = $2
FROM subtree s
WHERE i.id = s.id`

const purgeIssueQuery = `
DELETE FROM workspace_issues
WHERE id = $1 AND status = 'pending_deletion' AND purge_after <= $2`

const purgeImportedIssuesQuery = `
DELETE FROM workspace_issues
WHERE workspace_id = $1
  AND id = ANY($2::uuid[])
  AND status = 'active'`

var stampLabelsQuery = answeringIssue(`
    UPDATE workspace_issues
    SET version        = version + 1,
        field_versions = field_versions || jsonb_build_object('labels', version + 1),
        updated_at     = $3
    WHERE id = $1 AND version = $2`)

const ancestorsQuery = `
WITH RECURSIVE ancestry AS (
    SELECT id, parent_issue_id, 1 AS step
    FROM workspace_issues
    WHERE id = $1
    UNION ALL
    SELECT i.id, i.parent_issue_id, a.step + 1
    FROM workspace_issues i
    JOIN ancestry a ON i.id = a.parent_issue_id
    WHERE a.step <= $2
)
SELECT id FROM ancestry WHERE id <> $1`

const subtreeHeightQuery = `
WITH RECURSIVE subtree AS (
    SELECT id, 0 AS height
    FROM workspace_issues
    WHERE id = $1
    UNION ALL
    SELECT i.id, s.height + 1
    FROM workspace_issues i
    JOIN subtree s ON i.parent_issue_id = s.id
    WHERE s.height <= $2
)
SELECT max(height) FROM subtree`

var setParentQuery = answeringIssue(`
    UPDATE workspace_issues
    SET parent_issue_id = $3::uuid,
        depth           = $4,
        version         = version + 1,
        field_versions  = field_versions || jsonb_build_object('parent', version + 1),
        updated_at      = $5
    WHERE id = $1 AND version = $2`)

const rewriteSubtreeDepthQuery = `
WITH RECURSIVE subtree AS (
    SELECT id, $2::integer + 1 AS depth
    FROM workspace_issues
    WHERE parent_issue_id = $1
    UNION ALL
    SELECT i.id, s.depth + 1
    FROM workspace_issues i
    JOIN subtree s ON i.parent_issue_id = s.id
    WHERE s.depth < $3
)
UPDATE workspace_issues i
SET depth = s.depth, updated_at = $4
FROM subtree s
WHERE i.id = s.id AND i.depth <> s.depth`

const childrenQuery = `
SELECT` + issueColumns + issueJoins + `
WHERE i.parent_issue_id = $1
  AND i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))
ORDER BY i.created_at, i.id`

const progressQuery = `
SELECT s.category, count(*)
FROM workspace_issues i
JOIN workspace_workflow_states s ON s.id = i.state_id AND s.team_id = i.team_id
WHERE i.workspace_id = $1
  AND ($2::boolean IS TRUE OR i.team_id = ANY($3::uuid[]))
  AND ($4::uuid IS NULL OR i.team_id = $4)
  AND ($5::uuid IS NULL OR i.cycle_id = $5)
  AND ($6::uuid IS NULL OR i.project_id = $6)
  AND i.status = 'active'
  AND i.triage_state IS DISTINCT FROM 'waiting'
GROUP BY s.category`

const raisedSinceProjectStartQuery = `
SELECT count(*)
FROM workspace_issues i
JOIN workspace_projects p ON p.id = i.project_id
WHERE i.workspace_id = $1
  AND ($2::boolean IS TRUE OR i.team_id = ANY($3::uuid[]))
  AND i.project_id = $4::uuid
  AND i.created_at > p.created_at
  AND i.status = 'active'
  AND i.triage_state IS DISTINCT FROM 'waiting'`

const surroundingsQuery = `
SELECT * FROM (
SELECT il.issue_id::text AS issue_id,
       'label' AS found,
       l.id::text AS label_id,
       l.workspace_id::text AS workspace_id,
       coalesce(l.team_id::text, '') AS team_id,
       coalesce(l.group_id::text, '') AS group_id,
       l.name,
       l.color AS detail,
       0::bigint AS held
FROM workspace_issue_labels il
JOIN workspace_labels l ON l.id = il.label_id
WHERE il.issue_id = ANY($1::uuid[])
UNION ALL
SELECT DISTINCT r.target_issue_id::text, 'blocker', '', '', '', '', '', '', 0::bigint
FROM workspace_issue_relations r
JOIN workspace_issues b ON b.id = r.source_issue_id
JOIN workspace_workflow_states bs ON bs.id = b.state_id AND bs.team_id = b.team_id
WHERE r.kind = 'blocks'
  AND r.target_issue_id = ANY($1::uuid[])
  AND b.status = 'active'
  AND bs.category IN ('not_started', 'active')
UNION ALL
SELECT i.parent_issue_id::text, 'child', '', '', '', '', '', s.category, count(*)
FROM workspace_issues i
JOIN workspace_workflow_states s ON s.id = i.state_id AND s.team_id = i.team_id
WHERE i.workspace_id = $2
  AND ($3::boolean IS TRUE OR i.team_id = ANY($4::uuid[]))
  AND i.parent_issue_id = ANY($1::uuid[])
  AND i.status = 'active'
  AND i.triage_state IS DISTINCT FROM 'waiting'
GROUP BY i.parent_issue_id, s.category
) surroundings
ORDER BY issue_id, found, lower(name), label_id`

const (
	uniqueViolationCode  = "23505"
	referenceUniqueIndex = "workspace_issues_reference_key"
)

func answeringIssue(update string) string {
	return "WITH changed AS (" + update + "\n    RETURNING *\n)\nSELECT" + issueColumns + "\nFROM changed i" + besideIssue
}

func documentOf(document entity.Document) any {
	if document.Type == "" {
		return nil
	}

	encoded, err := document.Encode()
	if err != nil {
		return nil
	}

	return string(encoded)
}

func translateWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == uniqueViolationCode &&
		pgErr.ConstraintName == referenceUniqueIndex {
		return entity.ErrIssueReferenceTaken
	}

	return err
}

type issueRepository struct {
	db *postgres.Client
}

func New(db *postgres.Client) repository.Issue {
	return &issueRepository{db: db}
}

type scanner interface {
	Scan(dest ...any) error
}

func scanIssue(row scanner) (entity.Issue, error) {
	var (
		issue     entity.Issue
		id        string
		workspace string
		team      string
		createdBy string
		stateID   string
		category  string
		priority  string
		assignee  string

		status        string
		parent        string
		cycle         string
		project       string
		completedAt   sql.NullTime
		archivedAt    sql.NullTime
		fieldVersions []byte
		documented    string

		triageState   string
		triageSource  string
		triageDecider string
		triageAt      sql.NullTime
	)

	if err := row.Scan(
		&id,
		&workspace,
		&team,
		&issue.Number,
		&issue.Title,
		&issue.Version,
		&fieldVersions,
		&issue.Description,
		&documented,
		&priority,
		&assignee,
		&issue.Estimate,
		&issue.DueOn,
		&issue.StateEnteredAt,
		&completedAt,
		&status,
		&archivedAt,
		&parent,
		&issue.ParentReference,
		&issue.Depth,
		&cycle,
		&issue.CycleNumber,
		&project,
		&issue.ProjectName,
		&issue.ProjectSlug,
		&createdBy,
		&triageState,
		&triageSource,
		&triageDecider,
		&issue.TriageDecidedName,
		&triageAt,
		&issue.SCMAutomationSuppressed,
		&issue.CreatedAt,
		&issue.UpdatedAt,
		&issue.TeamKey,
		&issue.ReferenceKey,
		&stateID,
		&issue.State.Name,
		&category,
		&issue.State.Position,
		&issue.Rank,
	); err != nil {
		return entity.Issue{}, err
	}

	issue.State.Category = entity.StateCategory(category)
	issue.Priority = entity.IssuePriority(priority)
	issue.Status = entity.IssueStatus(status)
	issue.TriageState = entity.TriageState(triageState)
	issue.TriageSource = entity.TriageSource(triageSource)

	if triageAt.Valid {
		decided := triageAt.Time
		issue.TriageDecidedAt = &decided
	}

	if archivedAt.Valid {
		shelved := archivedAt.Time
		issue.ArchivedAt = &shelved
	}

	if completedAt.Valid {
		finished := completedAt.Time
		issue.CompletedAt = &finished
	}

	if len(fieldVersions) > 0 {
		if err := json.Unmarshal(fieldVersions, &issue.FieldVersions); err != nil {
			return entity.Issue{}, fmt.Errorf("decode issue field versions: %w", err)
		}
	}

	if documented == "" {
		issue.DescriptionDoc = entity.DocumentFromMarkdown(issue.Description)
	} else {
		document, err := entity.DecodeDocument([]byte(documented))
		if err != nil {
			return entity.Issue{}, fmt.Errorf("decode issue description: %w", err)
		}

		issue.DescriptionDoc = document
	}

	if issue.FieldVersions == nil {
		issue.FieldVersions = map[string]int{}
	}

	parsed, err := uuid.Parse(id)
	if err != nil {
		return entity.Issue{}, fmt.Errorf("parse issue id: %w", err)
	}

	issue.ID = parsed

	if issue.WorkspaceID, err = uuid.Parse(workspace); err != nil {
		return entity.Issue{}, fmt.Errorf("parse issue workspace id: %w", err)
	}

	if issue.TeamID, err = uuid.Parse(team); err != nil {
		return entity.Issue{}, fmt.Errorf("parse issue team id: %w", err)
	}

	if issue.State.ID, err = uuid.Parse(stateID); err != nil {
		return entity.Issue{}, fmt.Errorf("parse issue state id: %w", err)
	}

	if createdBy != "" {
		if issue.CreatedByAccountID, err = uuid.Parse(createdBy); err != nil {
			return entity.Issue{}, fmt.Errorf("parse issue author id: %w", err)
		}
	}

	if triageDecider != "" {
		if issue.TriageDecidedBy, err = uuid.Parse(triageDecider); err != nil {
			return entity.Issue{}, fmt.Errorf("parse triage decider id: %w", err)
		}
	}

	if assignee != "" {
		if issue.AssigneeAccountID, err = uuid.Parse(assignee); err != nil {
			return entity.Issue{}, fmt.Errorf("parse issue assignee id: %w", err)
		}
	}

	if parent != "" {
		if issue.ParentIssueID, err = uuid.Parse(parent); err != nil {
			return entity.Issue{}, fmt.Errorf("parse issue parent id: %w", err)
		}
	}

	if cycle != "" {
		if issue.CycleID, err = uuid.Parse(cycle); err != nil {
			return entity.Issue{}, fmt.Errorf("parse issue cycle id: %w", err)
		}
	}

	if project != "" {
		if issue.ProjectID, err = uuid.Parse(project); err != nil {
			return entity.Issue{}, fmt.Errorf("parse issue project id: %w", err)
		}
	}

	return issue, nil
}

func statusNames(statuses []entity.IssueStatus) []string {
	names := make([]string, 0, len(statuses))

	for _, status := range statuses {
		names = append(names, string(status))
	}

	return names
}

func teamIDs(scope entity.TeamScope) []string {
	ids := make([]string, 0, len(scope.TeamIDs))

	for _, id := range scope.TeamIDs {
		ids = append(ids, id.String())
	}

	return ids
}

func text(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}

	return id.String()
}

func (r *issueRepository) Create(ctx context.Context, issue entity.Issue) (entity.Issue, error) {
	if issue.ID == uuid.Nil {
		issue.ID = uuid.New()
	}

	createdAt, updatedAt := entity.OriginStamp(issue.Origin, time.Now().UTC())

	var author any

	if issue.CreatedByAccountID != uuid.Nil {
		author = issue.CreatedByAccountID.String()
	}

	created, err := scanIssue(r.db.Querier(ctx).QueryRowContext(
		ctx,
		insertIssueQuery,
		issue.ID.String(),
		issue.WorkspaceID.String(),
		issue.TeamID.String(),
		issue.Title,
		issue.State.ID.String(),
		author,
		createdAt,
		issue.Description,
		string(issue.Priority),
		text(issue.AssigneeAccountID),
		issue.Estimate,
		issue.DueOn,
		string(issue.TriageState),
		string(issue.TriageSource),
		text(issue.ProjectID),
		updatedAt,
		text(issue.CycleID),
		issue.Rank,
		documentOf(issue.DescriptionDoc),
	))
	if err != nil {
		if translated := translateWriteError(err); !errors.Is(translated, err) {
			return entity.Issue{}, translated
		}

		return entity.Issue{}, fmt.Errorf("insert issue: %w", err)
	}

	return created, nil
}

func (r *issueRepository) GetVisibleBrief(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	scope entity.TeamScope,
) (entity.Issue, error) {
	return r.visible(ctx, visibleBriefIssueQuery, workspaceID, issueID, scope)
}

func (r *issueRepository) GetVisible(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	scope entity.TeamScope,
) (entity.Issue, error) {
	issue, err := r.visible(ctx, visibleIssueQuery, workspaceID, issueID, scope)
	if err != nil {
		return entity.Issue{}, err
	}

	hydrated := []entity.Issue{issue}
	if err := r.hydrate(ctx, scope, hydrated); err != nil {
		return entity.Issue{}, err
	}

	return hydrated[0], nil
}

func (r *issueRepository) visible(
	ctx context.Context,
	statement string,
	workspaceID, issueID uuid.UUID,
	scope entity.TeamScope,
) (entity.Issue, error) {
	issue, err := scanIssue(r.db.Querier(ctx).QueryRowContext(
		ctx,
		statement,
		issueID.String(),
		workspaceID.String(),
		scope.AllTeams,
		teamIDs(scope),
	))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.Issue{}, entity.ErrIssueNotFound
		}

		return entity.Issue{}, fmt.Errorf("find visible issue: %w", err)
	}

	return issue, nil
}

func (r *issueRepository) VisibleExists(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	scope entity.TeamScope,
) error {
	var found bool

	if err := r.db.Querier(ctx).QueryRowContext(
		ctx,
		visibleIssueExistsQuery,
		issueID.String(),
		workspaceID.String(),
		scope.AllTeams,
		teamIDs(scope),
	).Scan(&found); err != nil {
		return fmt.Errorf("find visible issue: %w", err)
	}

	if !found {
		return entity.ErrIssueNotFound
	}

	return nil
}

func (r *issueRepository) GetVisibleByReference(
	ctx context.Context,
	workspaceID uuid.UUID,
	reference entity.IssueReference,
	scope entity.TeamScope,
) (entity.Issue, error) {
	issue, err := scanIssue(r.db.Querier(ctx).QueryRowContext(
		ctx,
		issueByReferenceQuery,
		workspaceID.String(),
		reference.Key,
		reference.Number,
		scope.AllTeams,
		teamIDs(scope),
	))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.Issue{}, entity.ErrIssueNotFound
		}

		return entity.Issue{}, fmt.Errorf("find issue by reference: %w", err)
	}

	hydrated := []entity.Issue{issue}
	if err := r.hydrate(ctx, scope, hydrated); err != nil {
		return entity.Issue{}, err
	}

	return hydrated[0], nil
}

func (r *issueRepository) ListVisibleByNumber(
	ctx context.Context,
	workspaceID uuid.UUID,
	number, limit int,
	scope entity.TeamScope,
) ([]entity.Issue, error) {
	rows, err := r.db.Querier(ctx).QueryContext(
		ctx,
		issuesByNumberQuery,
		workspaceID.String(),
		number,
		scope.AllTeams,
		teamIDs(scope),
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("find issues by number: %w", err)
	}

	defer func() { _ = rows.Close() }()

	issues := make([]entity.Issue, 0, limit)

	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, fmt.Errorf("scan issue: %w", err)
		}

		issues = append(issues, issue)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issues by number: %w", err)
	}

	if err := r.hydrate(ctx, scope, issues); err != nil {
		return nil, err
	}

	return issues, nil
}

func (r *issueRepository) ListVisible(
	ctx context.Context,
	scope entity.TeamScope,
	page entity.IssuePage,
) ([]entity.Issue, error) {
	statement, args := r.pageStatement(scope, page)

	rows, err := r.db.Querier(ctx).QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, fmt.Errorf("list visible issues: %w", err)
	}

	defer func() { _ = rows.Close() }()

	issues := make([]entity.Issue, 0, page.Limit)

	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, fmt.Errorf("scan issue: %w", err)
		}

		issues = append(issues, issue)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issues: %w", err)
	}

	if err := r.hydrate(ctx, scope, issues); err != nil {
		return nil, err
	}

	return issues, nil
}

type groupedScanner struct {
	rows *sql.Rows
	key  *string
}

func (s groupedScanner) Scan(dest ...any) error {
	return s.rows.Scan(append(dest, s.key)...)
}

func (r *issueRepository) ListVisibleByGroup(
	ctx context.Context,
	scope entity.TeamScope,
	page entity.IssuePage,
	groupBy entity.IssueGroupBy,
	tallies []entity.IssueGroupTally,
) ([]entity.IssueGroupSlice, error) {
	if _, known := groupKeys[groupBy]; !known {
		return nil, entity.ErrIssueGroupUnknown
	}

	statement, args := r.groupPageStatement(scope, page, groupBy, tallies)

	rows, err := r.db.Querier(ctx).QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, fmt.Errorf("list visible issues by group: %w", err)
	}

	defer func() { _ = rows.Close() }()

	issues := make([]entity.Issue, 0, page.Limit)
	groups := make([]string, 0, page.Limit)

	for rows.Next() {
		var group string

		issue, err := scanIssue(groupedScanner{rows: rows, key: &group})
		if err != nil {
			return nil, fmt.Errorf("scan grouped issue: %w", err)
		}

		issues = append(issues, issue)
		groups = append(groups, group)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate grouped issues: %w", err)
	}

	if err := r.hydrate(ctx, scope, issues); err != nil {
		return nil, err
	}

	return groupSlices(groups, issues), nil
}

func groupSlices(groups []string, issues []entity.Issue) []entity.IssueGroupSlice {
	grouped := make([]entity.IssueGroupSlice, 0)
	at := make(map[string]int, len(groups))

	for i, group := range groups {
		held, known := at[group]
		if !known {
			held = len(grouped)
			at[group] = held
			grouped = append(grouped, entity.IssueGroupSlice{Key: group})
		}

		grouped[held].Issues = append(grouped[held].Issues, issues[i])
	}

	return grouped
}

func (r *issueRepository) LowestRank(ctx context.Context, workspaceID uuid.UUID) (string, error) {
	var lowest string

	err := r.db.Querier(ctx).
		QueryRowContext(ctx, lowestRankQuery, workspaceID.String()).
		Scan(&lowest)
	if err != nil {
		return "", fmt.Errorf("find the lowest issue rank: %w", err)
	}

	return lowest, nil
}

func (r *issueRepository) hydrate(
	ctx context.Context,
	scope entity.TeamScope,
	issues []entity.Issue,
) error {
	if len(issues) == 0 {
		return nil
	}

	ids := make([]string, 0, len(issues))
	held := make(map[string][]*entity.Issue, len(issues))

	for i := range issues {
		id := issues[i].ID.String()
		ids = append(ids, id)
		held[id] = append(held[id], &issues[i])

		issues[i].Labels = nil
		issues[i].Blocked = false
		issues[i].Children = entity.IssueProgress{}
	}

	rows, err := r.db.Querier(ctx).QueryContext(
		ctx, surroundingsQuery, ids, scope.WorkspaceID.String(), scope.AllTeams, teamIDs(scope),
	)
	if err != nil {
		return fmt.Errorf("read what surrounds issues: %w", err)
	}

	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			issueID, found, labelID, workspace, team, group, name, detail string
			count                                                         int
		)

		if err := rows.Scan(
			&issueID, &found, &labelID, &workspace, &team, &group, &name, &detail, &count,
		); err != nil {
			return fmt.Errorf("scan what surrounds an issue: %w", err)
		}

		switch found {
		case "label":
			label, err := labelFrom(labelID, workspace, team, group, name, detail)
			if err != nil {
				return err
			}

			for _, issue := range held[issueID] {
				issue.Labels = append(issue.Labels, label)
			}
		case "blocker":
			for _, issue := range held[issueID] {
				issue.Blocked = true
			}
		case "child":
			for _, issue := range held[issueID] {
				if !issue.Children.Add(entity.StateCategory(detail), count) {
					return fmt.Errorf("unknown workflow state category %q", detail)
				}
			}
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate what surrounds issues: %w", err)
	}

	return nil
}

func labelFrom(id, workspace, team, group, name, color string) (entity.Label, error) {
	label := entity.Label{Name: name, Color: entity.LabelColor(color)}

	for _, identifier := range []struct {
		raw  string
		into *uuid.UUID
	}{
		{id, &label.ID}, {workspace, &label.WorkspaceID}, {team, &label.TeamID}, {group, &label.GroupID},
	} {
		if identifier.raw == "" {
			continue
		}

		parsed, err := uuid.Parse(identifier.raw)
		if err != nil {
			return entity.Label{}, fmt.Errorf("parse issue label: %w", err)
		}

		*identifier.into = parsed
	}

	return label, nil
}

func (r *issueRepository) LockByID(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	scope entity.TeamScope,
) (entity.Issue, error) {
	issue, err := scanIssue(r.db.Querier(ctx).QueryRowContext(
		ctx,
		lockIssueQuery,
		issueID.String(),
		workspaceID.String(),
		scope.AllTeams,
		teamIDs(scope),
	))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.Issue{}, entity.ErrIssueNotFound
		}

		return entity.Issue{}, fmt.Errorf("lock issue: %w", err)
	}

	return issue, nil
}

func (r *issueRepository) LockByIDs(
	ctx context.Context,
	workspaceID uuid.UUID,
	issueIDs []uuid.UUID,
	scope entity.TeamScope,
) ([]entity.Issue, error) {
	ordered := entity.LockOrder(issueIDs)
	if len(ordered) == 0 {
		return []entity.Issue{}, nil
	}

	wanted := make([]string, 0, len(ordered))
	for _, issueID := range ordered {
		wanted = append(wanted, issueID.String())
	}

	rows, err := r.db.Querier(ctx).QueryContext(
		ctx, lockIssuesByIDsQuery,
		wanted, workspaceID.String(), scope.AllTeams, teamIDs(scope),
	)
	if err != nil {
		return nil, fmt.Errorf("lock issues by id: %w", err)
	}

	defer func() { _ = rows.Close() }()

	issues := make([]entity.Issue, 0, len(ordered))

	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, fmt.Errorf("scan issue: %w", err)
		}

		issues = append(issues, issue)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate locked issues: %w", err)
	}

	return issues, nil
}

func (r *issueRepository) CyclesOf(
	ctx context.Context,
	workspaceID uuid.UUID,
	issueIDs []uuid.UUID,
	scope entity.TeamScope,
) (map[uuid.UUID]uuid.UUID, error) {
	held := map[uuid.UUID]uuid.UUID{}

	if len(issueIDs) == 0 {
		return held, nil
	}

	wanted := make([]string, 0, len(issueIDs))
	for _, issueID := range issueIDs {
		wanted = append(wanted, issueID.String())
	}

	rows, err := r.db.Querier(ctx).QueryContext(
		ctx, cyclesOfIssuesQuery,
		wanted, workspaceID.String(), scope.AllTeams, teamIDs(scope),
	)
	if err != nil {
		return nil, fmt.Errorf("read the cycles a set of issues is in: %w", err)
	}

	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var issueID, cycleID string

		if err := rows.Scan(&issueID, &cycleID); err != nil {
			return nil, fmt.Errorf("scan the cycle an issue is in: %w", err)
		}

		issue, err := uuid.Parse(issueID)
		if err != nil {
			return nil, fmt.Errorf("parse issue id: %w", err)
		}

		if cycleID == "" {
			held[issue] = uuid.Nil

			continue
		}

		cycle, err := uuid.Parse(cycleID)
		if err != nil {
			return nil, fmt.Errorf("parse cycle id: %w", err)
		}

		held[issue] = cycle
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate the cycles a set of issues is in: %w", err)
	}

	return held, nil
}

type issueAssignments struct {
	statement strings.Builder
	args      []any
}

func (a *issueAssignments) set(column, cast string, value any) {
	a.args = append(a.args, value)
	fmt.Fprintf(&a.statement, ",\n        %s = $%d%s", column, len(a.args), cast)
}

func (a *issueAssignments) setOrClear(column, cast string, value any, given, cleared bool) {
	switch {
	case cleared:
		a.set(column, cast, nil)
	case given:
		a.set(column, cast, value)
	}
}

func (r *issueRepository) Update(
	ctx context.Context,
	issueID uuid.UUID,
	expectedVersion int,
	change entity.IssueChange,
	timestamps *entity.StateTimestamps,
	changedAt time.Time,
) (entity.Issue, error) {
	delta, err := json.Marshal(change.FieldVersions(expectedVersion + 1))
	if err != nil {
		return entity.Issue{}, fmt.Errorf("encode issue field versions: %w", err)
	}

	assigned := issueAssignments{args: []any{issueID.String(), expectedVersion, delta, changedAt}}

	if change.Title != nil {
		assigned.set("title", "", *change.Title)
	}

	if change.StateID != nil {
		assigned.set("state_id", "::uuid", change.StateID.String())
	}

	if change.Description != nil {
		assigned.set("description", "", *change.Description)
	}

	if change.DescriptionDoc != nil {
		if described := documentOf(*change.DescriptionDoc); described != nil {
			assigned.set("description_doc", "::jsonb", described)
		}
	}

	if change.Priority != nil {
		assigned.set("priority", "", string(*change.Priority))
	}

	if change.Rank != nil {
		assigned.set("rank", "", *change.Rank)
	}

	assigned.setOrClear(
		"assignee_account_id", "::uuid", optionalPointer(change.Assignee), change.Assignee != nil, change.ClearAssignee,
	)
	assigned.setOrClear("estimate", "::integer", change.Estimate, change.Estimate != nil, change.ClearEstimate)
	assigned.setOrClear("due_on", "::date", change.DueOn, change.DueOn != nil, change.ClearDueOn)
	assigned.setOrClear(
		"cycle_id", "::uuid", optionalPointer(change.CycleID), change.CycleID != nil, change.ClearCycle,
	)
	assigned.setOrClear(
		"project_id", "::uuid", optionalPointer(change.ProjectID), change.ProjectID != nil, change.ClearProject,
	)

	if timestamps != nil {
		assigned.set("state_entered_at", "::timestamptz", timestamps.StateEnteredAt)
		assigned.set("completed_at", "::timestamptz", timestamps.CompletedAt)
	}

	return r.answered(
		ctx, "update issue",
		answeringIssue(fmt.Sprintf(updateIssueQuery, assigned.statement.String())),
		assigned.args...,
	)
}

func (r *issueRepository) answered(
	ctx context.Context,
	action, statement string,
	args ...any,
) (entity.Issue, error) {
	issue, err := scanIssue(r.db.Querier(ctx).QueryRowContext(ctx, statement, args...))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.Issue{}, entity.ErrIssueStale
		}

		return entity.Issue{}, fmt.Errorf("%s: %w", action, err)
	}

	return issue, nil
}

func (r *issueRepository) WithSurroundings(
	ctx context.Context,
	issue entity.Issue,
	scope entity.TeamScope,
) (entity.Issue, error) {
	hydrated := []entity.Issue{issue}
	if err := r.hydrate(ctx, scope, hydrated); err != nil {
		return entity.Issue{}, err
	}

	return hydrated[0], nil
}

func (r *issueRepository) RanksOf(
	ctx context.Context,
	workspaceID uuid.UUID,
	issueIDs []uuid.UUID,
	scope entity.TeamScope,
) (map[uuid.UUID]string, error) {
	ranks := make(map[uuid.UUID]string, len(issueIDs))

	if len(issueIDs) == 0 {
		return ranks, nil
	}

	wanted := make([]string, 0, len(issueIDs))
	for _, issueID := range issueIDs {
		wanted = append(wanted, issueID.String())
	}

	rows, err := r.db.Querier(ctx).QueryContext(
		ctx, ranksOfIssuesQuery, wanted, workspaceID.String(), scope.AllTeams, teamIDs(scope),
	)
	if err != nil {
		return nil, fmt.Errorf("read issue ranks: %w", err)
	}

	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			issueID uuid.UUID
			rank    string
		)

		if err := rows.Scan(&issueID, &rank); err != nil {
			return nil, fmt.Errorf("scan issue rank: %w", err)
		}

		ranks[issueID] = rank
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issue ranks: %w", err)
	}

	return ranks, nil
}

func (r *issueRepository) MoveToTeam(
	ctx context.Context,
	issueID uuid.UUID,
	expectedVersion int,
	teamID, stateID uuid.UUID,
	timestamps entity.StateTimestamps,
	changedAt time.Time,
) (entity.Issue, error) {
	delta, err := json.Marshal(map[string]int{
		entity.IssueFieldTeam:   expectedVersion + 1,
		entity.IssueFieldState:  expectedVersion + 1,
		entity.IssueFieldLabels: expectedVersion + 1,
		entity.IssueFieldCycle:  expectedVersion + 1,
	})
	if err != nil {
		return entity.Issue{}, fmt.Errorf("encode issue field versions: %w", err)
	}

	if _, err := r.db.Querier(ctx).ExecContext(ctx, dropTeamScopedLabelsQuery, issueID.String()); err != nil {
		return entity.Issue{}, fmt.Errorf("drop team-scoped issue labels: %w", err)
	}

	return r.answered(
		ctx, "move issue to another team", moveIssueTeamQuery,
		issueID.String(), expectedVersion, teamID.String(), stateID.String(),
		timestamps.StateEnteredAt, timestamps.CompletedAt, delta, changedAt,
	)
}

func (r *issueRepository) MoveIssuesToCycle(
	ctx context.Context,
	issueIDs []uuid.UUID,
	from uuid.UUID,
	cycleID *uuid.UUID,
	changedAt time.Time,
) (int, error) {
	if len(issueIDs) == 0 {
		return 0, nil
	}

	ids := make([]string, 0, len(issueIDs))
	for _, id := range issueIDs {
		ids = append(ids, id.String())
	}

	var destination any

	if cycleID != nil {
		destination = cycleID.String()
	}

	var origin any

	if from != uuid.Nil {
		origin = from.String()
	}

	outcome, err := r.db.Querier(ctx).ExecContext(
		ctx,
		moveIssuesToCycleQuery,
		ids,
		destination,
		changedAt,
		origin,
	)
	if err != nil {
		return 0, fmt.Errorf("move issues to another cycle: %w", err)
	}

	moved, err := outcome.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("count the issues moved: %w", err)
	}

	return int(moved), nil
}

func (r *issueRepository) SetStatus(
	ctx context.Context,
	issueID uuid.UUID,
	expectedVersion int,
	lifecycle entity.IssueLifecycle,
	changedAt time.Time,
) (entity.Issue, error) {
	return r.answered(
		ctx, "set issue status", setIssueStatusQuery,
		issueID.String(), expectedVersion, string(lifecycle.Status),
		lifecycle.ArchivedAt, lifecycle.DeletionRequestedAt, lifecycle.PurgeAfter, changedAt,
	)
}

func (r *issueRepository) Purge(ctx context.Context, issueID uuid.UUID, due time.Time) error {
	if _, err := r.db.Querier(ctx).ExecContext(
		ctx,
		rerootChildrenQuery,
		issueID.String(),
		due,
		entity.IssueMaxDepth,
	); err != nil {
		return fmt.Errorf("re-root the children of a purged issue: %w", err)
	}

	result, err := r.db.Querier(ctx).ExecContext(ctx, purgeIssueQuery, issueID.String(), due)
	if err != nil {
		return fmt.Errorf("purge issue: %w", err)
	}

	purged, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read purged issue count: %w", err)
	}

	if purged == 0 {
		return entity.ErrIssuePurgeNotDue
	}

	return nil
}

// PurgeImported is the revert's own delete, and it exists because Purge cannot serve it:
// Purge finishes the delayed deletion a person asked for, so it refuses anything that is
// not already soft-deleted with its grace period spent. An imported row was never
// soft-deleted and has no purge deadline, and putting one through the grace period instead
// would leave a reverted import as thousands of issues pending deletion for a month. The
// ledger has already named these rows and the caller has already proven they are untouched,
// so the only guard left here is the one a caller cannot check without racing: an issue
// somebody has since archived or queued for deletion is no longer the import's to remove.
func (r *issueRepository) PurgeImported(
	ctx context.Context,
	workspaceID uuid.UUID,
	ids []uuid.UUID,
) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	raw := make([]string, 0, len(ids))
	for _, id := range ids {
		raw = append(raw, id.String())
	}

	result, err := r.db.Querier(ctx).ExecContext(
		ctx, purgeImportedIssuesQuery, workspaceID.String(), raw,
	)
	if err != nil {
		return 0, fmt.Errorf("purge imported issues: %w", err)
	}

	purged, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("read purged imported issue count: %w", err)
	}

	return int(purged), nil
}

func (r *issueRepository) StampLabels(
	ctx context.Context,
	issueID uuid.UUID,
	expectedVersion int,
	changedAt time.Time,
) (entity.Issue, error) {
	return r.answered(
		ctx, "stamp issue labels", stampLabelsQuery, issueID.String(), expectedVersion, changedAt,
	)
}

func (r *issueRepository) ListVisibleByIDs(
	ctx context.Context,
	scope entity.TeamScope,
	issueIDs []uuid.UUID,
) ([]entity.Issue, error) {
	return r.byIDs(ctx, visibleIssuesByIDsQuery, scope, issueIDs)
}

func (r *issueRepository) ListDescribedByIDs(
	ctx context.Context,
	scope entity.TeamScope,
	issueIDs []uuid.UUID,
) ([]entity.Issue, error) {
	return r.byIDs(ctx, describedIssuesByIDsQuery, scope, issueIDs)
}

func (r *issueRepository) byIDs(
	ctx context.Context,
	query string,
	scope entity.TeamScope,
	issueIDs []uuid.UUID,
) ([]entity.Issue, error) {
	if len(issueIDs) == 0 {
		return []entity.Issue{}, nil
	}

	wanted := make([]string, 0, len(issueIDs))
	for _, issueID := range issueIDs {
		wanted = append(wanted, issueID.String())
	}

	rows, err := r.db.Querier(ctx).QueryContext(
		ctx, query,
		wanted, scope.WorkspaceID.String(), scope.AllTeams, teamIDs(scope),
	)
	if err != nil {
		return nil, fmt.Errorf("list visible issues by id: %w", err)
	}

	defer func() { _ = rows.Close() }()

	issues := make([]entity.Issue, 0, len(issueIDs))

	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, fmt.Errorf("scan issue: %w", err)
		}

		issues = append(issues, issue)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issues by id: %w", err)
	}

	if err := r.hydrate(ctx, scope, issues); err != nil {
		return nil, err
	}

	return issues, nil
}

func (r *issueRepository) CycleOf(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	scope entity.TeamScope,
) (uuid.UUID, error) {
	var held string

	err := r.db.Querier(ctx).QueryRowContext(
		ctx, cycleOfIssueQuery,
		issueID.String(), workspaceID.String(), scope.AllTeams, teamIDs(scope),
	).Scan(&held)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, entity.ErrIssueNotFound
		}

		return uuid.Nil, fmt.Errorf("read the cycle an issue is in: %w", err)
	}

	if held == "" {
		return uuid.Nil, nil
	}

	return uuid.Parse(held)
}

func (r *issueRepository) LockByCycleID(
	ctx context.Context,
	cycleID uuid.UUID,
) ([]entity.Issue, error) {
	rows, err := r.db.Querier(ctx).QueryContext(ctx, lockIssuesByCycleQuery, cycleID.String())
	if err != nil {
		return nil, fmt.Errorf("lock the issues of a cycle: %w", err)
	}

	defer func() { _ = rows.Close() }()

	issues := make([]entity.Issue, 0)

	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, fmt.Errorf("scan issue: %w", err)
		}

		issues = append(issues, issue)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate the issues of a cycle: %w", err)
	}

	return issues, nil
}

func (r *issueRepository) ListByStateID(
	ctx context.Context,
	stateID uuid.UUID,
) ([]entity.Issue, error) {
	rows, err := r.db.Querier(ctx).QueryContext(ctx, issuesByStateQuery, stateID.String())
	if err != nil {
		return nil, fmt.Errorf("list issues in a state: %w", err)
	}

	defer func() { _ = rows.Close() }()

	issues := make([]entity.Issue, 0)

	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, fmt.Errorf("scan issue: %w", err)
		}

		issues = append(issues, issue)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issues in a state: %w", err)
	}

	return issues, nil
}

func (r *issueRepository) ReassignState(ctx context.Context, fromStateID, toStateID uuid.UUID) error {
	if _, err := r.db.Querier(ctx).ExecContext(
		ctx,
		reassignStateQuery,
		fromStateID.String(),
		toStateID.String(),
		time.Now().UTC(),
	); err != nil {
		return fmt.Errorf("reassign issues to another state: %w", err)
	}

	return nil
}

func (r *issueRepository) Ancestors(ctx context.Context, issueID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.Querier(ctx).QueryContext(ctx, ancestorsQuery, issueID.String(), entity.IssueMaxDepth)
	if err != nil {
		return nil, fmt.Errorf("walk issue ancestry: %w", err)
	}

	defer func() { _ = rows.Close() }()

	ancestors := make([]uuid.UUID, 0, entity.IssueMaxDepth)

	for rows.Next() {
		var raw string

		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("scan ancestor id: %w", err)
		}

		ancestor, err := uuid.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("parse ancestor id: %w", err)
		}

		ancestors = append(ancestors, ancestor)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issue ancestry: %w", err)
	}

	return ancestors, nil
}

func (r *issueRepository) SubtreeHeight(ctx context.Context, issueID uuid.UUID) (int, error) {
	var height sql.NullInt64

	if err := r.db.Querier(ctx).QueryRowContext(
		ctx,
		subtreeHeightQuery,
		issueID.String(),
		entity.IssueMaxDepth,
	).Scan(&height); err != nil {
		return 0, fmt.Errorf("measure issue sub-tree: %w", err)
	}

	if !height.Valid {
		return 0, nil
	}

	return int(height.Int64), nil
}

func (r *issueRepository) SetParent(
	ctx context.Context,
	issueID uuid.UUID,
	expectedVersion int,
	parentID *uuid.UUID,
	depth int,
	changedAt time.Time,
) (entity.Issue, error) {
	reparented, err := r.answered(
		ctx, "set issue parent", setParentQuery,
		issueID.String(), expectedVersion, optionalPointer(parentID), depth, changedAt,
	)
	if err != nil {
		return entity.Issue{}, err
	}

	if _, err := r.db.Querier(ctx).ExecContext(
		ctx,
		rewriteSubtreeDepthQuery,
		issueID.String(),
		depth,
		entity.IssueMaxDepth,
		changedAt,
	); err != nil {
		return entity.Issue{}, fmt.Errorf("rewrite issue sub-tree depth: %w", err)
	}

	return reparented, nil
}

func (r *issueRepository) ListChildren(
	ctx context.Context,
	workspaceID, parentID uuid.UUID,
	scope entity.TeamScope,
) ([]entity.Issue, error) {
	rows, err := r.db.Querier(ctx).QueryContext(
		ctx,
		childrenQuery,
		parentID.String(),
		workspaceID.String(),
		scope.AllTeams,
		teamIDs(scope),
	)
	if err != nil {
		return nil, fmt.Errorf("list issue children: %w", err)
	}

	defer func() { _ = rows.Close() }()

	children := make([]entity.Issue, 0)

	for rows.Next() {
		child, err := scanIssue(rows)
		if err != nil {
			return nil, fmt.Errorf("scan issue child: %w", err)
		}

		children = append(children, child)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issue children: %w", err)
	}

	if err := r.hydrate(ctx, scope, children); err != nil {
		return nil, err
	}

	return children, nil
}

func (r *issueRepository) ProgressByCategory(
	ctx context.Context,
	scope entity.TeamScope,
	teamID *uuid.UUID,
) (entity.IssueProgress, error) {
	return r.summed(ctx, scope, teamID, nil, nil)
}

func (r *issueRepository) ProgressByCycle(
	ctx context.Context,
	scope entity.TeamScope,
	cycleID uuid.UUID,
) (entity.IssueProgress, error) {
	return r.summed(ctx, scope, nil, &cycleID, nil)
}

func (r *issueRepository) ProgressByProject(
	ctx context.Context,
	scope entity.TeamScope,
	projectID uuid.UUID,
) (entity.ProjectIssueProgress, error) {
	tallies, err := r.summed(ctx, scope, nil, nil, &projectID)
	if err != nil {
		return entity.ProjectIssueProgress{}, err
	}

	progress := entity.ProjectIssueProgress{IssueProgress: tallies}

	row := r.db.Querier(ctx).QueryRowContext(
		ctx,
		raisedSinceProjectStartQuery,
		scope.WorkspaceID.String(),
		scope.AllTeams,
		teamIDs(scope),
		projectID.String(),
	)

	if err := row.Scan(&progress.RaisedSinceStart); err != nil {
		return entity.ProjectIssueProgress{}, fmt.Errorf("count issues raised since the project started: %w", err)
	}

	return progress, nil
}

func (r *issueRepository) summed(
	ctx context.Context,
	scope entity.TeamScope,
	teamID, cycleID, projectID *uuid.UUID,
) (entity.IssueProgress, error) {
	rows, err := r.db.Querier(ctx).QueryContext(
		ctx,
		progressQuery,
		scope.WorkspaceID.String(),
		scope.AllTeams,
		teamIDs(scope),
		teamID,
		cycleID,
		projectID,
	)
	if err != nil {
		return entity.IssueProgress{}, fmt.Errorf("tally issue progress: %w", err)
	}

	defer func() { _ = rows.Close() }()

	var progress entity.IssueProgress

	for rows.Next() {
		var (
			category string
			issues   int
		)

		if err := rows.Scan(&category, &issues); err != nil {
			return entity.IssueProgress{}, fmt.Errorf("scan issue progress: %w", err)
		}

		if !progress.Add(entity.StateCategory(category), issues) {
			return entity.IssueProgress{}, fmt.Errorf("unknown workflow state category %q", category)
		}
	}

	if err := rows.Err(); err != nil {
		return entity.IssueProgress{}, fmt.Errorf("iterate issue progress: %w", err)
	}

	return progress, nil
}

const setSCMAutomationQuery = `
UPDATE workspace_issues
SET scm_automation_suppressed = $3,
    version                   = version + 1,
    field_versions            = field_versions || jsonb_build_object(
                                    'scmAutomation', (version + 1)::text::jsonb),
    updated_at                = now()
WHERE workspace_id = $1 AND id = $2`

func (r *issueRepository) SetSCMAutomationSuppressed(
	ctx context.Context,
	workspaceID, issueID uuid.UUID,
	suppressed bool,
) error {
	result, err := r.db.Querier(ctx).ExecContext(
		ctx, setSCMAutomationQuery, workspaceID, issueID, suppressed,
	)
	if err != nil {
		return fmt.Errorf("set source control automation on an issue: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read affected rows: %w", err)
	}

	if affected == 0 {
		return entity.ErrIssueNotFound
	}

	return nil
}
