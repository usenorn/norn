package scm_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	scmrepo "github.com/usenorn/norn/internal/repository/scm"
)

func TestAMappedIdentityCarriesTheNameOfWhoItBelongsTo(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_scm")
	ctx := context.Background()
	_, stored := connectedRepository(t, client)
	identities := scmrepo.NewSCMIdentity(client)

	named, unnamed := uuid.New(), uuid.New()

	for id, name := range map[uuid.UUID]string{named: "Rae Chen", unnamed: ""} {
		if _, err := client.ExecContext(
			ctx,
			`INSERT INTO accounts (id, status, email, display_name, timezone)
             VALUES ($1, 'active', $2, $3, 'UTC')`,
			id, id.String()+"@northwind.example", name,
		); err != nil {
			t.Fatalf("create the account: %v", err)
		}
	}

	want := map[string]string{"rae": "Rae Chen", "sam": unnamed.String() + "@northwind.example"}

	for login, accountID := range map[string]uuid.UUID{"rae": named, "sam": unnamed} {
		created, err := identities.Create(ctx, entity.SCMIdentity{
			WorkspaceID: stored.WorkspaceID,
			AccountID:   accountID,
			Provider:    entity.SCMProviderGitHub,
			Login:       login,
		})
		if err != nil {
			t.Fatalf("Create(%s) = %v", login, err)
		}

		if created.AccountName != want[login] {
			t.Errorf("Create(%s) named %q, want %q", login, created.AccountName, want[login])
		}
	}

	listed, err := identities.List(ctx, stored.WorkspaceID)
	if err != nil || len(listed) != 2 {
		t.Fatalf("List() = %+v, %v; want both identities", listed, err)
	}

	for _, identity := range listed {
		if identity.AccountName != want[identity.Login] {
			t.Errorf("List() named %s %q, want %q", identity.Login, identity.AccountName, want[identity.Login])
		}
	}
}
