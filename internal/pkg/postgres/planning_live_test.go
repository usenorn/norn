package postgres_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/pkg/postgres"
)

func TestEveryConnectionPlansWithTheValuesItWasGiven(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("NORN_POSTGRES_DSN"))
	if dsn == "" {
		t.Skip("NORN_POSTGRES_DSN is unset, so there is no database to test")
	}

	client, cleanup, err := postgres.New(config.Postgres{
		DSN:             dsn,
		MaxConns:        2,
		MinConns:        1,
		MaxConnLifetime: time.Hour,
		MaxConnIdleTime: 30 * time.Minute,
		ConnectTimeout:  10 * time.Second,

		StatementTimeout:       2 * time.Minute,
		LockTimeout:            30 * time.Second,
		IdleTransactionTimeout: time.Minute,
	})
	if err != nil {
		t.Fatalf("connect to postgres: %v", err)
	}

	t.Cleanup(cleanup)

	var mode string

	if err := client.QueryRowContext(context.Background(), "SHOW plan_cache_mode").Scan(&mode); err != nil {
		t.Fatalf("read plan_cache_mode: %v", err)
	}

	if mode != "force_custom_plan" {
		t.Fatalf(
			"plan_cache_mode is %q. With a generic plan the optional-filter switches in the list "+
				"queries cannot be folded away and an issue read scans the whole workspace",
			mode,
		)
	}

	for setting, want := range map[string]string{
		"jit": "off", "statement_timeout": "2min", "lock_timeout": "30s",
		"idle_in_transaction_session_timeout": "1min",
	} {
		var held string

		if err := client.QueryRowContext(
			context.Background(), "SELECT current_setting($1)", setting,
		).Scan(&held); err != nil {
			t.Fatalf("read %s: %v", setting, err)
		}

		if held != want {
			t.Errorf("%s is %q, want %q", setting, held, want)
		}
	}
}
