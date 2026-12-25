package audit

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/postgres/postgrestest"
)

func TestAnEventKeepsTheNamesHeldWhenItHappened(t *testing.T) {
	client := postgrestest.Scratch(t, "norn_audit_names")
	events := New(client)
	ctx := context.Background()

	var workspace, named, unnamed uuid.UUID

	for statement, into := range map[string]*uuid.UUID{
		"INSERT INTO workspaces (slug, name) VALUES ('northwind', 'Northwind') RETURNING id": &workspace,
		`INSERT INTO accounts (status, email, display_name, timezone, kind)
VALUES ('active', 'rae@northwind.test', 'Rae', 'UTC', 'person') RETURNING id`: &named,
		`INSERT INTO accounts (status, email, display_name, timezone, kind)
VALUES ('active', 'ida@northwind.test', '', 'UTC', 'person') RETURNING id`: &unnamed,
	} {
		if err := client.QueryRowContext(ctx, statement).Scan(into); err != nil {
			t.Fatalf("write the fixture: %v", err)
		}
	}

	for name, asked := range map[string]struct {
		actor entity.AuditActor
		want  string
	}{
		"a named account":               {entity.AuditActor{AccountID: named}, "Rae"},
		"an account without a name":     {entity.AuditActor{AccountID: unnamed}, "ida@northwind.test"},
		"a name the caller already had": {entity.AuditActor{AccountID: named, Name: "Rae Quill"}, "Rae Quill"},
	} {
		t.Run(name, func(t *testing.T) {
			asked.actor.Kind = entity.ActorKindUser
			resource := uuid.New()

			if err := events.Record(ctx, entity.AuditEntry{
				WorkspaceID: workspace, Action: entity.AuditSignedIn, Outcome: entity.AuditSucceeded,
				Actor: asked.actor, ResourceKind: "issue", ResourceID: resource,
			}); err != nil {
				t.Fatalf("record: %v", err)
			}

			var held, within string
			if err := client.QueryRowContext(
				ctx, "SELECT actor_name, workspace_name FROM audit_events WHERE resource_id = $1", resource,
			).Scan(&held, &within); err != nil {
				t.Fatalf("read it back: %v", err)
			}

			if held != asked.want || within != "Northwind" {
				t.Errorf("held %q in %q, want %q in Northwind", held, within, asked.want)
			}
		})
	}
}
