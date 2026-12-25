package apitoken

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
)

func TestTheLatestCredentialIsFoundForEachOwner(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_latest_tokens")
	ctx := context.Background()

	owners := make([]uuid.UUID, 3)
	for i, email := range []string{"rae@northwind.test", "ida@northwind.test", "mina@northwind.test"} {
		if err := client.QueryRowContext(ctx, `
INSERT INTO accounts (status, email, display_name, timezone, kind)
VALUES ('active', $1, $1, 'UTC', 'person') RETURNING id`, email).Scan(&owners[i]); err != nil {
			t.Fatalf("write an account: %v", err)
		}
	}

	for i, issued := range []struct {
		owner uuid.UUID
		name  string
		age   string
	}{{owners[0], "old", "2 days"}, {owners[0], "new", "1 day"}, {owners[1], "only", "3 days"}} {
		if _, err := client.ExecContext(ctx, `
INSERT INTO api_tokens (account_id, name, token_hash, created_at, expires_at, scopes)
VALUES ($1, $2, decode(lpad(to_hex($3::int), 64, '0'), 'hex'), now() - $4::interval, now() + interval '1 day', '{issue:read}')`,
			issued.owner, issued.name, i, issued.age); err != nil {
			t.Fatalf("write a credential: %v", err)
		}
	}

	tokens, err := New(client).ListLatestByOwners(ctx, owners)
	if err != nil {
		t.Fatalf("read the latest: %v", err)
	}

	found := map[uuid.UUID]string{}
	for _, token := range tokens {
		found[token.AccountID] = token.Name
	}

	if len(found) != 2 || found[owners[0]] != "new" || found[owners[1]] != "only" {
		t.Errorf("found %v, want the newest of each owner that has one", found)
	}
}
