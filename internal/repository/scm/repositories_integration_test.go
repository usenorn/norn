package scm_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/crypter"
	"github.com/usenorn/norn/internal/pkg/postgres"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
	"github.com/usenorn/norn/internal/repository"
	scmrepo "github.com/usenorn/norn/internal/repository/scm"
)

func connectedRepository(
	t *testing.T,
	client *postgres.Client,
) (repository.SCMRepository, entity.SCMRepository) {
	t.Helper()

	ctx := context.Background()

	var (
		workspaceID  = uuid.New()
		connectionID = uuid.New()
		accountID    = uuid.New()
	)

	if _, err := client.ExecContext(
		ctx,
		"INSERT INTO workspaces (id, slug, name) VALUES ($1, $2, $3)",
		workspaceID, "northwind-"+workspaceID.String()[:8], "Northwind",
	); err != nil {
		t.Fatalf("create the workspace: %v", err)
	}

	if _, err := client.ExecContext(
		ctx,
		`INSERT INTO accounts (id, status, email, display_name, timezone)
         VALUES ($1, 'active', $2, 'Rae', 'UTC')`,
		accountID, accountID.String()+"@northwind.example",
	); err != nil {
		t.Fatalf("create the account: %v", err)
	}

	if _, err := client.ExecContext(
		ctx,
		`INSERT INTO workspace_scm_connections
             (id, workspace_id, provider, integration_account_id, owner_account_id)
         VALUES ($1, $2, $3, $4, $4)`,
		connectionID, workspaceID, entity.SCMProviderGitHub, accountID,
	); err != nil {
		t.Fatalf("create the connection: %v", err)
	}

	sealer, err := crypter.New(config.Security{})
	if err != nil {
		t.Fatalf("build the crypter: %v", err)
	}

	repositories := scmrepo.NewSCMRepository(client, sealer)

	stored, err := repositories.Create(ctx, repository.SCMRepositoryInput{
		Repository: entity.SCMRepository{
			ConnectionID: connectionID,
			WorkspaceID:  workspaceID,
			Provider:     entity.SCMProviderGitHub,
			FullName:     "northwind/api",
			MirrorLabel:  "norn",
			PollInterval: 5 * time.Minute,
		},
	})
	if err != nil {
		t.Fatalf("connect the repository: %v", err)
	}

	return repositories, stored
}

func TestRepositorySettingsComeBackFromPostgresAsTheyWereWritten(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_scm")
	repositories, stored := connectedRepository(t, client)

	ctx := context.Background()

	if stored.AnnounceDescription {
		t.Fatal("a newly connected repository announces the description, want the title alone")
	}

	settings := repository.SCMRepositorySettings{
		MirrorLabel:         "northwind",
		SyncDirection:       entity.MirrorInbound,
		WebhooksDisabled:    false,
		AnnounceDescription: true,
		PollInterval:        17 * time.Minute,
	}

	written, err := repositories.UpdateSettings(ctx, stored.ID, settings)
	if err != nil {
		t.Fatalf("update the repository settings: %v", err)
	}

	read, err := repositories.GetByID(ctx, stored.WorkspaceID, stored.ID)
	if err != nil {
		t.Fatalf("read the repository back: %v", err)
	}

	for _, got := range []entity.SCMRepository{written, read} {
		if got.MirrorLabel != settings.MirrorLabel {
			t.Errorf("mirror label came back %q, want %q", got.MirrorLabel, settings.MirrorLabel)
		}

		if got.SyncDirection != settings.SyncDirection {
			t.Errorf("direction came back %q, want %q", got.SyncDirection, settings.SyncDirection)
		}

		if got.WebhooksDisabled {
			t.Error("the repository came back polling, want it reachable by webhook — two booleans "+
				"read in the wrong order come back looking alike")
		}

		if !got.AnnounceDescription {
			t.Error("the repository came back announcing the title alone, want the description too")
		}

		if got.PollInterval != settings.PollInterval {
			t.Errorf("interval came back %s, want %s", got.PollInterval, settings.PollInterval)
		}

		if got.FullName != stored.FullName {
			t.Errorf("full name came back %q, want %q", got.FullName, stored.FullName)
		}
	}
}
