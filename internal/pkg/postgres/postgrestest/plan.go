package postgrestest

import (
	"context"
	"strings"
	"testing"

	"github.com/usenorn/norn/internal/pkg/postgres"
)

func OrderedPlan(t *testing.T, client *postgres.Client, statement string, args ...any) string {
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
