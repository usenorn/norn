package issue

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
)

func planOf(t *testing.T, client *postgres.Client, statement string, args ...any) string {
	t.Helper()

	ctx := context.Background()

	conn, err := client.Conn(ctx)
	if err != nil {
		t.Fatalf("take a connection: %v", err)
	}

	defer func() { _ = conn.Close() }()

	for _, setting := range []string{
		"SET enable_seqscan = off",
		"SET enable_bitmapscan = off",
		"SET enable_sort = off",
		"SET enable_incremental_sort = off",
	} {
		if _, err := conn.ExecContext(ctx, setting); err != nil {
			t.Fatalf("%s: %v", setting, err)
		}
	}

	rows, err := conn.QueryContext(ctx, "EXPLAIN (COSTS OFF) "+statement, args...)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}

	defer func() { _ = rows.Close() }()

	var plan strings.Builder

	for rows.Next() {
		var line string

		if err := rows.Scan(&line); err != nil {
			t.Fatalf("read the plan: %v", err)
		}

		plan.WriteString(line + "\n")
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("read the plan: %v", err)
	}

	return plan.String()
}

func TestEverySingleKeySortIsReadInOrderFromAnIndex(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_issue_plans")
	repository := &issueRepository{db: client}
	scope := entity.TeamScope{WorkspaceID: uuid.New(), AllTeams: true, IncludePrivate: true}

	indexed := []entity.IssueSortField{
		entity.IssueSortFieldCreatedAt,
		entity.IssueSortFieldUpdatedAt,
		entity.IssueSortFieldPriority,
		entity.IssueSortFieldDueOn,
		entity.IssueSortFieldEstimate,
		entity.IssueSortFieldRank,
	}

	for _, field := range indexed {
		for _, descending := range []bool{false, true} {
			statement, args := repository.pageStatement(scope, entity.IssuePage{
				Limit:    50,
				Statuses: []entity.IssueStatus{entity.IssueStatusActive},
				Sort:     []entity.IssueSort{{Field: field, Descending: descending}},
			})

			plan := planOf(t, client, statement, args...)

			if strings.Contains(plan, "Sort") {
				t.Errorf(
					"sorting by %s (descending=%t) sorts the whole workspace before it can return a "+
						"page:\n%s", field, descending, plan,
				)
			}
		}
	}
}
