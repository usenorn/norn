package postgrestest

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"

	"github.com/usenorn/norn/db"
	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/pkg/postgres"
)

const (
	setupTimeout = 60 * time.Second
	dropTimeout  = 30 * time.Second
)

func Scratch(t *testing.T, prefix string) *postgres.Client {
	t.Helper()

	dsn := os.Getenv("NORN_TEST_POSTGRES_DSN")
	if os.Getenv("NORN_TEST_INTEGRATION") != "true" || dsn == "" {
		t.Skip("set NORN_TEST_INTEGRATION=true and NORN_TEST_POSTGRES_DSN to run this")
	}

	name := fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())

	scratch, err := scratchDSN(dsn, name)
	if err != nil {
		t.Fatalf("%v", err)
	}

	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open the server: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()

	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+name); err != nil {
		_ = admin.Close()

		t.Fatalf("create the scratch database: %v", err)
	}

	t.Cleanup(func() {
		done, stop := context.WithTimeout(context.Background(), dropTimeout)
		defer stop()

		if _, err := admin.ExecContext(done, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("the scratch database %s was left behind: %v", name, err)
		}

		if err := admin.Close(); err != nil {
			t.Errorf("close the server connection: %v", err)
		}
	})

	client, cleanup, err := postgres.New(config.Postgres{
		DSN:             scratch,
		MaxConns:        4,
		MinConns:        1,
		MaxConnLifetime: time.Hour,
		MaxConnIdleTime: 30 * time.Minute,
		ConnectTimeout:  10 * time.Second,
	})
	if err != nil {
		t.Fatalf("connect to the scratch database: %v", err)
	}

	t.Cleanup(cleanup)

	var reached string

	if err := client.DB.QueryRowContext(ctx, "SELECT current_database()").Scan(&reached); err != nil {
		t.Fatalf("read which database the connection reached: %v", err)
	}

	if reached != name {
		t.Fatalf(
			"the connection reached %q, want the scratch database %q. Migrating anything other "+
				"than the database this test created would write fixtures into somebody's data.",
			reached, name,
		)
	}

	migrate(ctx, t, client)

	return client
}

func migrate(ctx context.Context, t *testing.T, client *postgres.Client) {
	t.Helper()

	fsys, err := db.PostgresMigrations()
	if err != nil {
		t.Fatalf("open the migrations: %v", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, client.DB, fsys, goose.WithAllowOutofOrder(true))
	if err != nil {
		t.Fatalf("build the migrator: %v", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("migrate the scratch database: %v", err)
	}
}

func scratchDSN(dsn, name string) (string, error) {
	parsed, err := url.Parse(dsn)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
		return "", fmt.Errorf("NORN_TEST_POSTGRES_DSN is not a postgres url: %q", dsn)
	}

	if strings.ContainsAny(name, `"; `) {
		return "", fmt.Errorf("refusing to build a database named %q", name)
	}

	parsed.Path = "/" + name

	return parsed.String(), nil
}
