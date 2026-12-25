package querystats

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
)

type statsKey struct{}

type startedKey struct{}

type Stats struct {
	statements atomic.Int64
	nanos      atomic.Int64
}

func (s *Stats) Statements() int64 {
	return s.statements.Load()
}

func (s *Stats) Duration() time.Duration {
	return time.Duration(s.nanos.Load())
}

func Into(ctx context.Context) (context.Context, *Stats) {
	stats := &Stats{}

	return context.WithValue(ctx, statsKey{}, stats), stats
}

func From(ctx context.Context) (*Stats, bool) {
	stats, ok := ctx.Value(statsKey{}).(*Stats)

	return stats, ok
}

type Tracer struct{}

func (Tracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	if _, ok := From(ctx); !ok {
		return ctx
	}

	return context.WithValue(ctx, startedKey{}, time.Now())
}

func (Tracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	stats, ok := From(ctx)
	if !ok {
		return
	}

	started, ok := ctx.Value(startedKey{}).(time.Time)
	if !ok {
		return
	}

	stats.statements.Add(1)
	stats.nanos.Add(int64(time.Since(started)))
}
