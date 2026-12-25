package tracing_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/usenorn/norn/internal/config"
	"github.com/usenorn/norn/internal/observability/tracing"
)

const secret = "s3cr3t-value"

func recorded(t *testing.T) (context.Context, *tracetest.SpanRecorder) {
	t.Helper()

	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	ctx, _ := tracing.From(provider).Start(t.Context(), "request")

	return ctx, recorder
}

func only(t *testing.T, recorder *tracetest.SpanRecorder) sdktrace.ReadOnlySpan {
	t.Helper()

	ended := recorder.Ended()
	if len(ended) != 1 {
		t.Fatalf("%d spans ended, want one", len(ended))
	}

	return ended[0]
}

func written(span sdktrace.ReadOnlySpan) string {
	return fmt.Sprint(
		span.Name(), span.Attributes(), span.Events(), span.Status(), span.Resource().Attributes(),
	)
}

func TestAStatementCarriesItsTextAndNeverItsArguments(t *testing.T) {
	ctx, recorder := recorded(t)
	statement := "SELECT id FROM accounts WHERE email = $1"

	ended := tracing.Statements{}.TraceQueryStart(ctx, nil, pgx.TraceQueryStartData{
		SQL: statement, Args: []any{secret},
	})
	tracing.Statements{}.TraceQueryEnd(ended, nil, pgx.TraceQueryEndData{Err: &pgconn.PgError{
		Code: "22P02", Message: "invalid input syntax for type uuid: " + secret,
	}})

	span := only(t, recorder)
	seen := written(span)

	if span.Name() != "SELECT" || !strings.Contains(seen, statement) || !strings.Contains(seen, "22P02") {
		t.Fatalf("the span says %s", seen)
	}

	if strings.Contains(seen, secret) {
		t.Fatalf("an argument reached the span: %s", seen)
	}
}

func TestACommandCarriesItsNameAndNeverItsKeyOrValue(t *testing.T) {
	ctx, recorder := recorded(t)
	command := redis.NewStatusCmd(ctx, "set", "session:"+secret, secret)

	if err := (tracing.Commands{}).ProcessHook(func(context.Context, redis.Cmder) error {
		return errors.New("refused " + secret)
	})(ctx, command); err == nil {
		t.Fatal("the hook swallowed the failure")
	}

	span := only(t, recorder)
	if span.Name() != "set" || strings.Contains(written(span), secret) {
		t.Fatalf("the span says %s", written(span))
	}
}

func TestAnOutboundCallCarriesItsHostAndNeverItsAddress(t *testing.T) {
	carried := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		carried <- r.Header.Get("Traceparent")
	}))
	t.Cleanup(server.Close)

	for name, carries := range map[string]bool{"a stranger": false, "norn itself": true} {
		t.Run(name, func(t *testing.T) {
			ctx, recorder := recorded(t)

			request, err := http.NewRequestWithContext(
				ctx, http.MethodGet, server.URL+"/bot"+secret+"/getMe?token="+secret, nil,
			)
			if err != nil {
				t.Fatalf("building the request failed: %v", err)
			}

			request.Header.Set("Authorization", secret)

			answer, err := (&tracing.Transport{Carries: carries}).RoundTrip(request)
			if err != nil {
				t.Fatalf("the call failed: %v", err)
			}

			_ = answer.Body.Close()

			span := only(t, recorder)
			if !strings.Contains(written(span), "127.0.0.1") || strings.Contains(written(span), secret) {
				t.Fatalf("the span says %s", written(span))
			}

			if got := <-carried; (got != "") != carries {
				t.Fatalf("the receiver was sent traceparent %q", got)
			}

			if request.Header.Get("Traceparent") != "" {
				t.Fatal("the caller's own request was changed")
			}
		})
	}
}

func TestNothingIsRecordedOutsideATrace(t *testing.T) {
	ctx, recorder := recorded(t)

	for name, outside := range map[string]context.Context{
		"no trace": t.Context(), "a detached one": tracing.Detach(ctx),
	} {
		if _, _, started := tracing.Beneath(outside, "query"); started {
			t.Errorf("%s: a span was started", name)
		}
	}

	if trace.SpanContextFromContext(tracing.Detach(ctx)).TraceID() != trace.SpanContextFromContext(ctx).TraceID() {
		t.Error("detaching lost the trace id")
	}

	if len(recorder.Ended()) != 0 {
		t.Errorf("%d spans were recorded", len(recorder.Ended()))
	}
}

func TestTheRatioBoundsWhatACallerAsksToHaveSampled(t *testing.T) {
	tracer, cleanup, err := tracing.New(config.Observability{
		TracesEndpoint: "http://127.0.0.1:1", TracesRatio: 0, TracesFlushTimeout: 1,
	}, config.App{Name: "norn"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("building the tracer failed: %v", err)
	}

	t.Cleanup(cleanup)

	_, span := tracer.Join(t.Context(), propagation.MapCarrier{
		"traceparent": "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
	}, "request")
	defer span.End()

	if span.IsRecording() {
		t.Error("a caller made an instance that samples nothing record its request")
	}

	if got := span.SpanContext().TraceID().String(); got != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Errorf("the trace id is %s, want the caller's", got)
	}
}

func BenchmarkAStatementWithTracingOff(b *testing.B) {
	ctx, _ := tracing.Off().Start(b.Context(), "request")
	asked := pgx.TraceQueryStartData{SQL: "SELECT id FROM accounts WHERE email = $1"}

	b.ReportAllocs()

	for b.Loop() {
		tracing.Statements{}.TraceQueryEnd(
			tracing.Statements{}.TraceQueryStart(ctx, nil, asked), nil, pgx.TraceQueryEndData{},
		)
	}
}
