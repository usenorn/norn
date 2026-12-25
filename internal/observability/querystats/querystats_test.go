package querystats

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestEveryFinishedStatementIsCountedAgainstItsRequest(t *testing.T) {
	ctx, stats := Into(context.Background())
	tracer := Tracer{}

	for range 3 {
		started := tracer.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{})
		tracer.TraceQueryEnd(started, nil, pgx.TraceQueryEndData{})
	}

	if stats.Statements() != 3 {
		t.Fatalf("counted %d statements, want 3", stats.Statements())
	}

	if stats.Duration() <= 0 {
		t.Fatal("three statements took no time at all; the database time is not being added up")
	}
}

func TestAStatementOutsideARequestIsNotMeasured(t *testing.T) {
	tracer := Tracer{}
	ctx := context.Background()

	started := tracer.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{})
	if started != ctx {
		t.Fatal("a statement with nothing to report to still paid for a context value")
	}

	tracer.TraceQueryEnd(started, nil, pgx.TraceQueryEndData{})
}

func TestRequestsDoNotShareACount(t *testing.T) {
	first, firstStats := Into(context.Background())
	_, secondStats := Into(context.Background())
	tracer := Tracer{}

	tracer.TraceQueryEnd(tracer.TraceQueryStart(first, nil, pgx.TraceQueryStartData{}), nil, pgx.TraceQueryEndData{})

	if firstStats.Statements() != 1 || secondStats.Statements() != 0 {
		t.Fatalf("counts leaked between requests: %d and %d", firstStats.Statements(), secondStats.Statements())
	}
}
