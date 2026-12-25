package session

import (
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/valkey"
)

func TestOneOfManyConcurrentRequestsClaimsARefresh(t *testing.T) {
	if os.Getenv("NORN_TEST_INTEGRATION") != "true" {
		t.Skip("set NORN_TEST_INTEGRATION=true to run against the local stores")
	}

	cfg, err := config.New("")
	if err != nil {
		t.Fatalf("loading configuration failed: %v", err)
	}

	client, closeClient, err := valkey.New(cfg.Valkey)
	if err != nil {
		t.Fatalf("connecting failed: %v", err)
	}

	t.Cleanup(closeClient)

	sessions := New(client, cfg.Session)
	tokenHash := entity.HashSessionToken(uuid.NewString())

	var (
		claims   atomic.Int64
		requests sync.WaitGroup
	)

	for range 20 {
		requests.Go(func() {
			claimed, err := sessions.ClaimRefresh(t.Context(), tokenHash, time.Second)
			if err != nil {
				t.Errorf("claiming failed: %v", err)
			}

			if claimed {
				claims.Add(1)
			}
		})
	}

	requests.Wait()

	if claims.Load() != 1 {
		t.Fatalf("%d requests claimed the refresh, want exactly one", claims.Load())
	}
}
