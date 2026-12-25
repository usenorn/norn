package job

import (
	"context"

	"github.com/hibiken/asynq"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/observability/tracing"
)

const (
	messagingSystem = "asynq"
	traceIDKey      = "trace_id"
)

func Traced(tracer *tracing.Tracer) asynq.MiddlewareFunc {
	return func(next asynq.Handler) asynq.Handler {
		if !tracer.Enabled() {
			return next
		}

		return asynq.HandlerFunc(func(ctx context.Context, task *asynq.Task) error {
			queue, _ := asynq.GetQueueName(ctx)
			id, _ := asynq.GetTaskID(ctx)

			ctx, span := tracer.Join(
				ctx, propagation.MapCarrier(task.Headers()), task.Type(),
				trace.WithSpanKind(trace.SpanKindConsumer),
				trace.WithAttributes(
					semconv.MessagingSystemKey.String(messagingSystem),
					semconv.MessagingOperationName("process"),
					semconv.MessagingDestinationName(queue),
					semconv.MessagingMessageID(id),
				),
			)
			defer span.End()

			err := next.ProcessTask(
				logging.With(ctx, traceIDKey, span.SpanContext().TraceID().String()), task,
			)
			tracing.Fail(span, err)

			return err
		})
	}
}
