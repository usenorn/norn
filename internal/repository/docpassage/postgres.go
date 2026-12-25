package docpassage

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/repository"
)

const outdatedDocsQuery = `
SELECT d.id
FROM workspace_docs d
WHERE d.workspace_id = $1
  AND NOT EXISTS (
      SELECT 1 FROM workspace_doc_passages p
      WHERE p.doc_id = d.id AND p.doc_version = d.version)
ORDER BY d.id
LIMIT $2`

const replacePassagesQuery = `
WITH cut AS (
    SELECT * FROM unnest($4::integer[], $5::text[], $6::text[]) AS passage (position, heading, body)
), dropped AS (
    DELETE FROM workspace_doc_passages p
    WHERE p.doc_id = $1 AND p.workspace_id = $2
      AND p.position <> ALL($4::integer[])
), kept AS (
    UPDATE workspace_doc_passages p
    SET doc_version = $3
    FROM cut
    WHERE p.doc_id = $1 AND p.workspace_id = $2 AND p.position = cut.position
      AND p.heading = cut.heading AND p.body = cut.body
), rewritten AS (
    UPDATE workspace_doc_passages p
    SET doc_version = $3, heading = cut.heading, body = cut.body, created_at = now()
    FROM cut
    WHERE p.doc_id = $1 AND p.workspace_id = $2 AND p.position = cut.position
      AND (p.heading <> cut.heading OR p.body <> cut.body)
)
INSERT INTO workspace_doc_passages (workspace_id, doc_id, doc_version, position, heading, body)
SELECT $2, $1, $3, cut.position, cut.heading, cut.body
FROM cut
WHERE NOT EXISTS (
    SELECT 1 FROM workspace_doc_passages p
    WHERE p.doc_id = $1 AND p.workspace_id = $2 AND p.position = cut.position)`

type docPassageRepository struct {
	db *postgres.Client
}

func New(db *postgres.Client) repository.DocPassage {
	return &docPassageRepository{db: db}
}

func (r *docPassageRepository) Replace(ctx context.Context, doc entity.Doc) error {
	cut := doc.Passages()

	var (
		positions = make([]int, 0, len(cut))
		headings  = make([]string, 0, len(cut))
		bodies    = make([]string, 0, len(cut))
	)

	for _, passage := range cut {
		positions = append(positions, passage.Position)
		headings = append(headings, passage.Heading)
		bodies = append(bodies, passage.Body)
	}

	if _, err := r.db.Querier(ctx).ExecContext(
		ctx, replacePassagesQuery,
		doc.ID.String(), doc.WorkspaceID.String(), doc.Version, positions, headings, bodies,
	); err != nil {
		return fmt.Errorf("replace doc passages: %w", err)
	}

	return nil
}

func (r *docPassageRepository) Outdated(
	ctx context.Context,
	workspaceID uuid.UUID,
	limit int,
) ([]uuid.UUID, error) {
	rows, err := r.db.Querier(ctx).QueryContext(ctx, outdatedDocsQuery, workspaceID, limit)
	if err != nil {
		return nil, fmt.Errorf("list docs with outdated passages: %w", err)
	}

	defer func() { _ = rows.Close() }()

	var docIDs []uuid.UUID

	for rows.Next() {
		var docID uuid.UUID
		if err := rows.Scan(&docID); err != nil {
			return nil, fmt.Errorf("scan doc with outdated passages: %w", err)
		}

		docIDs = append(docIDs, docID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read docs with outdated passages: %w", err)
	}

	return docIDs, nil
}
