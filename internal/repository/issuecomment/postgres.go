package issuecomment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/repository"
)

type issueCommentRepository struct {
	db *postgres.Client
}

func New(db *postgres.Client) repository.IssueComment {
	return &issueCommentRepository{db: db}
}

const commentColumns = `
       c.id,
       c.workspace_id,
       c.issue_id,
       coalesce(c.parent_comment_id::text, ''),
       coalesce(c.author_account_id::text, ''),
       coalesce(a.display_name, ''),
       c.author_kind,
       c.body,
       coalesce(c.body_doc::text, ''),
       c.edited_at,
       c.deleted_at,
       c.version,
       c.created_at,
       c.updated_at`

const commentJoins = `
FROM workspace_issue_comments c
LEFT JOIN accounts a ON a.id = c.author_account_id`

const createCommentQuery = `
WITH created AS (
    INSERT INTO workspace_issue_comments
        (workspace_id, issue_id, parent_comment_id, author_account_id, author_kind, body,
         body_doc, created_at, updated_at)
    SELECT $1, $2, nullif($3, '')::uuid, author.id, author.kind, $5, $8::jsonb, $6, $7
    FROM accounts author
    WHERE author.id = $4::uuid
    RETURNING *
)
SELECT` + commentColumns + `
FROM created c
LEFT JOIN accounts a ON a.id = c.author_account_id`

const commentByIDQuery = `SELECT` + commentColumns + commentJoins + `
WHERE c.id = $1 AND c.workspace_id = $2`

const lockCommentQuery = commentByIDQuery + `
FOR UPDATE OF c`

const threadRootsQuery = `SELECT` + commentColumns + commentJoins + `
WHERE c.issue_id = $1
  AND c.parent_comment_id IS NULL
  AND ($2::boolean IS NOT TRUE
       OR (c.created_at, c.id) > ($3::timestamptz, $4::uuid))
ORDER BY c.created_at, c.id
LIMIT $5`

const cursorBeforeQuery = `
WITH target AS (
    SELECT coalesce(c.parent_comment_id, c.id) AS root_id
    FROM workspace_issue_comments c
    WHERE c.id = $2 AND c.issue_id = $1
), root AS (
    SELECT r.created_at, r.id
    FROM workspace_issue_comments r
    JOIN target ON r.id = target.root_id
)
SELECT p.created_at, p.id
FROM workspace_issue_comments p, root
WHERE p.issue_id = $1
  AND p.parent_comment_id IS NULL
  AND (p.created_at, p.id) < (root.created_at, root.id)
ORDER BY p.created_at DESC, p.id DESC
LIMIT 1`

const repliesQuery = `SELECT` + commentColumns + commentJoins + `
WHERE c.parent_comment_id = ANY($1::uuid[])
ORDER BY c.created_at, c.id`

const surroundingsQuery = `
SELECT m.comment_id::text AS comment_id,
       'mention' AS found,
       '' AS reaction,
       m.kind AS kind,
       coalesce(m.account_id::text, '') AS account_id,
       coalesce(m.team_id::text, '') AS team_id,
       m.mentioned_name AS name,
       m.visible AS visible,
       m.created_at AS created_at
FROM workspace_issue_comment_mentions m
WHERE m.comment_id = ANY($1::uuid[])
UNION ALL
SELECT r.comment_id::text, 'reaction', r.reaction, '', r.account_id::text, '', '', true, r.created_at
FROM workspace_issue_comment_reactions r
WHERE r.comment_id = ANY($1::uuid[])
ORDER BY found, reaction, created_at, name`

const visibleMentionsQuery = `
SELECT m.kind,
       coalesce(m.account_id::text, ''),
       coalesce(m.team_id::text, ''),
       m.mentioned_name
FROM workspace_issue_comment_mentions m
WHERE m.comment_id = $1 AND m.visible
ORDER BY m.created_at, m.mentioned_name`

const recordMentionsQuery = `
INSERT INTO workspace_issue_comment_mentions
    (comment_id, workspace_id, kind, account_id, team_id, mentioned_name, visible)
SELECT c.id, c.workspace_id, named.kind, nullif(named.account_id, '')::uuid, nullif(named.team_id, '')::uuid, named.name, named.visible
FROM workspace_issue_comments c
CROSS JOIN unnest($2::text[], $3::text[], $4::text[], $5::text[], $6::boolean[])
    AS named (kind, account_id, team_id, name, visible)
WHERE c.id = $1
ON CONFLICT DO NOTHING`

const clearMentionsQuery = `
DELETE FROM workspace_issue_comment_mentions
WHERE comment_id = $1`

const editCommentQuery = `
WITH edited AS (
    UPDATE workspace_issue_comments
    SET body = $2, body_doc = $4::jsonb, edited_at = $3, updated_at = $3, version = version + 1
    WHERE id = $1 AND deleted_at IS NULL
    RETURNING *
)
SELECT` + commentColumns + `
FROM edited c
LEFT JOIN accounts a ON a.id = c.author_account_id`

const tombstoneCommentQuery = `
UPDATE workspace_issue_comments
SET body = '', body_doc = NULL, edited_at = NULL, deleted_at = $2, updated_at = $2, version = version + 1
WHERE id = $1 AND deleted_at IS NULL`

const purgeImportedCommentsQuery = `
DELETE FROM workspace_issue_comments
WHERE workspace_id = $1
  AND id = ANY($2::uuid[])
  AND deleted_at IS NULL
  AND edited_at IS NULL`

const reactQuery = `
INSERT INTO workspace_issue_comment_reactions (comment_id, account_id, reaction)
VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING`

const unreactQuery = `
DELETE FROM workspace_issue_comment_reactions
WHERE comment_id = $1 AND account_id = $2 AND reaction = $3`

const visibleAudienceQuery = `
SELECT m.account_id,
       a.display_name,
       (m.role = 'admin' OR t.visibility = 'public' OR tm.account_id IS NOT NULL)
FROM workspace_memberships m
JOIN accounts a ON a.id = m.account_id AND coalesce(a.display_name, '') <> ''
JOIN workspace_teams t ON t.id = $2::uuid AND t.workspace_id = m.workspace_id
LEFT JOIN workspace_team_members tm ON tm.team_id = t.id AND tm.account_id = m.account_id
WHERE m.workspace_id = $1
  AND m.account_id = ANY($3::uuid[])`

type scanner interface {
	Scan(dest ...any) error
}

func text(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}

	return id.String()
}

func identifiers(ids []uuid.UUID) []string {
	raw := make([]string, 0, len(ids))
	for _, id := range ids {
		raw = append(raw, id.String())
	}

	return raw
}

func scanComment(row scanner) (entity.IssueComment, error) {
	var (
		comment              entity.IssueComment
		id, workspace, issue string
		parent, author, kind string
		documented           string
		edited, deleted      sql.NullTime
	)

	if err := row.Scan(
		&id, &workspace, &issue, &parent, &author, &comment.AuthorName, &kind,
		&comment.Body, &documented, &edited, &deleted, &comment.Version, &comment.CreatedAt, &comment.UpdatedAt,
	); err != nil {
		return entity.IssueComment{}, err
	}

	if documented == "" {
		comment.BodyDoc = entity.DocumentFromMarkdown(comment.Body)
	} else {
		document, err := entity.DecodeDocument([]byte(documented))
		if err != nil {
			return entity.IssueComment{}, fmt.Errorf("decode comment body: %w", err)
		}

		comment.BodyDoc = document
	}

	comment.AuthorKind = entity.AccountKind(kind)

	if edited.Valid {
		comment.EditedAt = &edited.Time
	}

	if deleted.Valid {
		comment.DeletedAt = &deleted.Time
	}

	parsed, err := uuid.Parse(id)
	if err != nil {
		return entity.IssueComment{}, fmt.Errorf("parse comment id: %w", err)
	}

	comment.ID = parsed

	if comment.WorkspaceID, err = uuid.Parse(workspace); err != nil {
		return entity.IssueComment{}, fmt.Errorf("parse comment workspace id: %w", err)
	}

	if comment.IssueID, err = uuid.Parse(issue); err != nil {
		return entity.IssueComment{}, fmt.Errorf("parse comment issue id: %w", err)
	}

	if parent != "" {
		if comment.ParentCommentID, err = uuid.Parse(parent); err != nil {
			return entity.IssueComment{}, fmt.Errorf("parse comment parent id: %w", err)
		}
	}

	if author != "" {
		if comment.AuthorAccountID, err = uuid.Parse(author); err != nil {
			return entity.IssueComment{}, fmt.Errorf("parse comment author id: %w", err)
		}
	}

	return comment, nil
}

func (r *issueCommentRepository) query(
	ctx context.Context,
	query string,
	args ...any,
) ([]entity.IssueComment, error) {
	rows, err := r.db.Querier(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("read comments: %w", err)
	}

	defer func() { _ = rows.Close() }()

	comments := make([]entity.IssueComment, 0)

	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, fmt.Errorf("scan comment: %w", err)
		}

		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate comments: %w", err)
	}

	return comments, nil
}

func (r *issueCommentRepository) find(
	ctx context.Context,
	query string,
	args ...any,
) (entity.IssueComment, error) {
	comment, err := scanComment(r.db.Querier(ctx).QueryRowContext(ctx, query, args...))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.IssueComment{}, entity.ErrIssueCommentNotFound
		}

		return entity.IssueComment{}, fmt.Errorf("find comment: %w", err)
	}

	return comment, nil
}

func (r *issueCommentRepository) Create(
	ctx context.Context,
	comment entity.IssueComment,
) (entity.IssueComment, error) {
	createdAt, updatedAt := entity.OriginStamp(comment.Origin, time.Now().UTC())

	created, err := scanComment(r.db.Querier(ctx).QueryRowContext(
		ctx, createCommentQuery,
		comment.WorkspaceID.String(),
		comment.IssueID.String(),
		text(comment.ParentCommentID),
		comment.AuthorAccountID.String(),
		comment.Body,
		createdAt,
		updatedAt,
		documentOf(comment.BodyDoc),
	))
	if err != nil {
		return entity.IssueComment{}, fmt.Errorf("create comment: %w", err)
	}

	return created, nil
}

func (r *issueCommentRepository) GetBrief(
	ctx context.Context,
	workspaceID, commentID uuid.UUID,
) (entity.IssueComment, error) {
	return r.find(ctx, commentByIDQuery, commentID.String(), workspaceID.String())
}

func (r *issueCommentRepository) GetByID(
	ctx context.Context,
	workspaceID, commentID uuid.UUID,
) (entity.IssueComment, error) {
	return r.hydrated(ctx, commentByIDQuery, commentID.String(), workspaceID.String())
}

func (r *issueCommentRepository) LockByID(
	ctx context.Context,
	workspaceID, commentID uuid.UUID,
) (entity.IssueComment, error) {
	return r.hydrated(ctx, lockCommentQuery, commentID.String(), workspaceID.String())
}

func (r *issueCommentRepository) hydrated(
	ctx context.Context,
	query string,
	args ...any,
) (entity.IssueComment, error) {
	comment, err := r.find(ctx, query, args...)
	if err != nil {
		return entity.IssueComment{}, err
	}

	found := []entity.IssueComment{comment}
	if err := r.hydrate(ctx, found); err != nil {
		return entity.IssueComment{}, err
	}

	return found[0], nil
}

func (r *issueCommentRepository) ListThread(
	ctx context.Context,
	issueID uuid.UUID,
	page entity.CommentPage,
) ([]entity.IssueComment, error) {
	cursorCreatedAt := time.Time{}
	cursorID := uuid.Nil.String()

	if page.Cursor != nil {
		cursorCreatedAt = page.Cursor.CreatedAt
		cursorID = page.Cursor.CommentID.String()
	}

	roots, err := r.query(
		ctx, threadRootsQuery,
		issueID.String(), page.Cursor != nil, cursorCreatedAt, cursorID, page.Limit,
	)
	if err != nil {
		return nil, err
	}

	if len(roots) == 0 {
		return roots, nil
	}

	rootIDs := make([]uuid.UUID, 0, len(roots))
	for _, root := range roots {
		rootIDs = append(rootIDs, root.ID)
	}

	replies, err := r.query(ctx, repliesQuery, identifiers(rootIDs))
	if err != nil {
		return nil, err
	}

	thread := make([]entity.IssueComment, 0, len(roots)+len(replies))
	thread = append(thread, roots...)
	thread = append(thread, replies...)

	if err := r.hydrate(ctx, thread); err != nil {
		return nil, err
	}

	at := make(map[uuid.UUID]int, len(roots))
	for i := range roots {
		at[thread[i].ID] = i
	}

	for _, reply := range thread[len(roots):] {
		index, ok := at[reply.ParentCommentID]
		if !ok {
			continue
		}

		thread[index].Replies = append(thread[index].Replies, reply)
	}

	return thread[:len(roots)], nil
}

func (r *issueCommentRepository) hydrate(
	ctx context.Context,
	comments []entity.IssueComment,
) error {
	if len(comments) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, 0, len(comments))
	at := make(map[uuid.UUID]int, len(comments))

	for i, comment := range comments {
		ids = append(ids, comment.ID)
		at[comment.ID] = i
	}

	rows, err := r.db.Querier(ctx).QueryContext(ctx, surroundingsQuery, identifiers(ids))
	if err != nil {
		return fmt.Errorf("read what surrounds comments: %w", err)
	}

	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var (
			commentID              uuid.UUID
			found, reaction, kind  string
			account, team, mention string
			visible                bool
			createdAt              time.Time
		)

		if err := rows.Scan(
			&commentID, &found, &reaction, &kind, &account, &team, &mention, &visible, &createdAt,
		); err != nil {
			return fmt.Errorf("scan what surrounds a comment: %w", err)
		}

		accountID, err := identifier(account)
		if err != nil {
			return fmt.Errorf("parse account beside a comment: %w", err)
		}

		index, ok := at[commentID]
		if !ok {
			continue
		}

		if found == "reaction" {
			comments[index].Reactions = tally(
				comments[index].Reactions, entity.CommentReaction(reaction), accountID,
			)

			continue
		}

		teamID, err := identifier(team)
		if err != nil {
			return fmt.Errorf("parse mentioned team id: %w", err)
		}

		comments[index].Mentions = append(comments[index].Mentions, entity.CommentMention{
			Kind:      entity.MentionKind(kind),
			AccountID: accountID,
			TeamID:    teamID,
			Name:      mention,
			Visible:   visible,
		})
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate what surrounds comments: %w", err)
	}

	return nil
}

func identifier(raw string) (uuid.UUID, error) {
	if raw == "" {
		return uuid.Nil, nil
	}

	return uuid.Parse(raw)
}

func tally(
	tallies []entity.CommentReactionTally,
	reaction entity.CommentReaction,
	accountID uuid.UUID,
) []entity.CommentReactionTally {
	for i := range tallies {
		if tallies[i].Reaction == reaction {
			tallies[i].Accounts = append(tallies[i].Accounts, accountID)

			return tallies
		}
	}

	return append(tallies, entity.CommentReactionTally{
		Reaction: reaction,
		Accounts: []uuid.UUID{accountID},
	})
}

func (r *issueCommentRepository) Edit(
	ctx context.Context,
	commentID uuid.UUID,
	body string,
	document entity.Document,
	at time.Time,
) (entity.IssueComment, error) {
	return r.hydrated(ctx, editCommentQuery, commentID.String(), body, at, documentOf(document))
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

func (r *issueCommentRepository) Tombstone(
	ctx context.Context,
	commentID uuid.UUID,
	at time.Time,
) error {
	return r.write(ctx, "delete comment", tombstoneCommentQuery, commentID.String(), at)
}

func (r *issueCommentRepository) PurgeImported(
	ctx context.Context,
	workspaceID uuid.UUID,
	ids []uuid.UUID,
) error {
	if len(ids) == 0 {
		return nil
	}

	if _, err := r.db.Querier(ctx).ExecContext(
		ctx, purgeImportedCommentsQuery, workspaceID.String(), identifiers(ids),
	); err != nil {
		return fmt.Errorf("purge imported comments: %w", err)
	}

	return nil
}

func (r *issueCommentRepository) write(
	ctx context.Context,
	action, query string,
	args ...any,
) error {
	result, err := r.db.Querier(ctx).ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}

	if affected == 0 {
		return entity.ErrIssueCommentNotFound
	}

	return nil
}

func (r *issueCommentRepository) RecordMentions(
	ctx context.Context,
	commentID uuid.UUID,
	mentions []entity.CommentMention,
) error {
	if len(mentions) == 0 {
		return nil
	}

	var (
		kinds    = make([]string, 0, len(mentions))
		accounts = make([]string, 0, len(mentions))
		teams    = make([]string, 0, len(mentions))
		names    = make([]string, 0, len(mentions))
		visible  = make([]bool, 0, len(mentions))
	)

	for _, mention := range mentions {
		kinds = append(kinds, string(mention.Kind))
		accounts = append(accounts, text(mention.AccountID))
		teams = append(teams, text(mention.TeamID))
		names = append(names, mention.Name)
		visible = append(visible, mention.Visible)
	}

	if _, err := r.db.Querier(ctx).ExecContext(
		ctx, recordMentionsQuery, commentID.String(), kinds, accounts, teams, names, visible,
	); err != nil {
		return fmt.Errorf("record comment mentions: %w", err)
	}

	return nil
}

func (r *issueCommentRepository) ClearMentions(ctx context.Context, commentID uuid.UUID) error {
	if _, err := r.db.Querier(ctx).ExecContext(
		ctx, clearMentionsQuery, commentID.String(),
	); err != nil {
		return fmt.Errorf("clear comment mentions: %w", err)
	}

	return nil
}

func (r *issueCommentRepository) CursorBefore(
	ctx context.Context,
	issueID, commentID uuid.UUID,
) (*entity.CommentCursor, error) {
	var cursor entity.CommentCursor

	err := r.db.Querier(ctx).QueryRowContext(
		ctx, cursorBeforeQuery, issueID.String(), commentID.String(),
	).Scan(&cursor.CreatedAt, &cursor.CommentID)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("read comment cursor: %w", err)
	default:
		return &cursor, nil
	}
}

func (r *issueCommentRepository) Mentioned(
	ctx context.Context,
	commentID uuid.UUID,
) ([]entity.CommentMention, error) {
	rows, err := r.db.Querier(ctx).QueryContext(ctx, visibleMentionsQuery, commentID.String())
	if err != nil {
		return nil, fmt.Errorf("read visible comment mentions: %w", err)
	}

	defer func() { _ = rows.Close() }()

	mentions := make([]entity.CommentMention, 0)

	for rows.Next() {
		var (
			mention       entity.CommentMention
			kind          string
			account, team string
		)

		if err := rows.Scan(&kind, &account, &team, &mention.Name); err != nil {
			return nil, fmt.Errorf("scan visible comment mention: %w", err)
		}

		mention.Kind = entity.MentionKind(kind)
		mention.Visible = true

		if account != "" {
			if mention.AccountID, err = uuid.Parse(account); err != nil {
				return nil, fmt.Errorf("parse mentioned account id: %w", err)
			}
		}

		if team != "" {
			if mention.TeamID, err = uuid.Parse(team); err != nil {
				return nil, fmt.Errorf("parse mentioned team id: %w", err)
			}
		}

		mentions = append(mentions, mention)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read visible comment mentions: %w", err)
	}

	return mentions, nil
}

func (r *issueCommentRepository) Audience(
	ctx context.Context,
	workspaceID, teamID uuid.UUID,
	accountIDs []uuid.UUID,
) ([]repository.CommentAudience, error) {
	if len(accountIDs) == 0 {
		return nil, nil
	}

	rows, err := r.db.Querier(ctx).QueryContext(
		ctx, visibleAudienceQuery,
		workspaceID.String(), teamID.String(), identifiers(accountIDs),
	)
	if err != nil {
		return nil, fmt.Errorf("read comment audience: %w", err)
	}

	defer func() { _ = rows.Close() }()

	audience := make([]repository.CommentAudience, 0, len(accountIDs))

	for rows.Next() {
		var (
			member  repository.CommentAudience
			account string
		)

		if err := rows.Scan(&account, &member.Name, &member.Visible); err != nil {
			return nil, fmt.Errorf("scan comment audience: %w", err)
		}

		if member.AccountID, err = uuid.Parse(account); err != nil {
			return nil, fmt.Errorf("parse audience account id: %w", err)
		}

		audience = append(audience, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate comment audience: %w", err)
	}

	return audience, nil
}

func (r *issueCommentRepository) React(
	ctx context.Context,
	commentID, accountID uuid.UUID,
	reaction entity.CommentReaction,
) error {
	if _, err := r.db.Querier(ctx).ExecContext(
		ctx, reactQuery, commentID.String(), accountID.String(), string(reaction),
	); err != nil {
		return fmt.Errorf("react to comment: %w", err)
	}

	return nil
}

func (r *issueCommentRepository) Unreact(
	ctx context.Context,
	commentID, accountID uuid.UUID,
	reaction entity.CommentReaction,
) error {
	if _, err := r.db.Querier(ctx).ExecContext(
		ctx, unreactQuery, commentID.String(), accountID.String(), string(reaction),
	); err != nil {
		return fmt.Errorf("remove comment reaction: %w", err)
	}

	return nil
}
