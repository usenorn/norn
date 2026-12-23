package eventstream

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/pkg/valkey"
	"github.com/usenorn/norn/internal/repository"
)

func integrationStream(t *testing.T) repository.EventStream {
	t.Helper()

	if os.Getenv("NORN_TEST_INTEGRATION") != "true" {
		t.Skip("set NORN_TEST_INTEGRATION=true to run against the local stores")
	}

	cfg, err := config.New("")
	if err != nil {
		t.Fatalf("loading configuration failed: %v", err)
	}

	writer, closeWriter, err := valkey.New(cfg.Valkey)
	if err != nil {
		t.Fatalf("connecting failed: %v", err)
	}

	t.Cleanup(closeWriter)

	reader, closeReader, err := NewReadClient(cfg.Valkey)
	if err != nil {
		t.Fatalf("connecting the reader failed: %v", err)
	}

	t.Cleanup(closeReader)

	return New(writer, reader)
}

func TestOneReadCoversSeveralWorkspacesAndCanBeWoken(t *testing.T) {
	stream := integrationStream(t)
	ctx := context.Background()
	reader, quiet, busy := uuid.New(), uuid.New(), uuid.New()
	cursors := map[uuid.UUID]string{quiet: "0-0", busy: "0-0"}

	type answer struct {
		events []entity.Event
		err    error
	}

	answers := make(chan answer, 1)
	read := func() {
		events, err := stream.Read(ctx, reader, cursors)
		answers <- answer{events, err}
	}
	settle := func() answer {
		select {
		case got := <-answers:
			return got
		case <-time.After(5 * time.Second):
			t.Fatal("the read stayed blocked")

			return answer{}
		}
	}

	go read()
	time.Sleep(50 * time.Millisecond)

	if err := stream.Publish(ctx, entity.Event{WorkspaceID: busy, Kind: entity.EventIssueCreated}); err != nil {
		t.Fatalf("publishing failed: %v", err)
	}

	got := settle()
	if got.err != nil || len(got.events) != 1 || got.events[0].WorkspaceID != busy {
		t.Fatalf("read %+v (%v), want the busy workspace's event", got.events, got.err)
	}

	cursors[busy] = got.events[0].ID

	go read()
	time.Sleep(50 * time.Millisecond)

	if err := stream.Wake(ctx, reader); err != nil {
		t.Fatalf("waking failed: %v", err)
	}

	if woken := settle(); woken.err != nil || len(woken.events) != 0 {
		t.Fatalf("a woken read returned %+v (%v), want nothing", woken.events, woken.err)
	}
}
