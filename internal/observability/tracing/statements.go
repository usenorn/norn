package tracing

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
)

const unnamedStatement = "query"

type statementKey struct{}

type Statements struct{}

func (Statements) TraceQueryStart(ctx context.Context, _ *pgx.Conn, asked pgx.TraceQueryStartData) context.Context {
	if !trace.SpanFromContext(ctx).IsRecording() {
		return ctx
	}

	operation := operationOf(asked.SQL)

	started, span, _ := Beneath(ctx, operation,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			semconv.DBSystemNamePostgreSQL,
			semconv.DBOperationName(operation),
			semconv.DBQueryText(asked.SQL),
		),
	)

	return context.WithValue(started, statementKey{}, span)
}

func (Statements) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, answered pgx.TraceQueryEndData) {
	span, ok := ctx.Value(statementKey{}).(trace.Span)
	if !ok {
		return
	}

	if !errors.Is(answered.Err, pgx.ErrNoRows) {
		Fail(span, answered.Err)
	}

	span.End()
}

func operationOf(statement string) string {
	statement = strings.TrimSpace(statement)

	end := strings.IndexFunc(statement, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z')
	})
	if end >= 0 {
		statement = statement[:end]
	}

	if statement == "" {
		return unnamedStatement
	}

	return strings.ToUpper(statement)
}
