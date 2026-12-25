package postgres

import (
	"context"
	"database/sql"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func readsTracking(count int, most *atomic.Int32) []func(context.Context) error {
	var running atomic.Int32

	reads := make([]func(context.Context) error, 0, count)

	for range count {
		reads = append(reads, func(context.Context) error {
			most.Store(max(most.Load(), running.Add(1)))
			time.Sleep(time.Millisecond)
			running.Add(-1)

			return nil
		})
	}

	return reads
}

func TestReadsRunTogetherUpToTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var most atomic.Int32

		if err := (&Client{}).Concurrently(context.Background(), 3, readsTracking(7, &most)...); err != nil {
			t.Fatalf("Concurrently: %v", err)
		}

		if most.Load() != 3 {
			t.Fatalf("%d reads ran at once, want 3", most.Load())
		}
	})
}

func TestReadsInsideATransactionRunOneAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var most atomic.Int32

		ctx := context.WithValue(context.Background(), txKey{}, &sql.Tx{})

		if err := (&Client{}).Concurrently(ctx, 3, readsTracking(4, &most)...); err != nil {
			t.Fatalf("Concurrently: %v", err)
		}

		if most.Load() != 1 {
			t.Fatalf("%d reads shared one transaction's connection at once", most.Load())
		}
	})
}

func TestAFailedReadIsReportedAndStopsTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		failure := errors.New("no such column")
		started := 0

		err := (&Client{}).Concurrently(context.Background(), 2,
			func(ctx context.Context) error {
				<-ctx.Done()

				return ctx.Err()
			},
			func(context.Context) error { return failure },
			func(context.Context) error {
				started++

				return nil
			},
		)

		if !errors.Is(err, failure) || started != 0 {
			t.Fatalf("returned %v after starting %d more reads, want the first failure and none", err, started)
		}
	})
}

func TestReadsAbandonedByTheCallerReportIt(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := (&Client{}).Concurrently(ctx, 2, func(context.Context) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("returned %v, want context.Canceled", err)
	}
}
