package tracing

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
)

const pipelineOperation = "pipeline"

type Commands struct{}

func (Commands) DialHook(next redis.DialHook) redis.DialHook {
	return next
}

func (Commands) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, command redis.Cmder) error {
		if !trace.SpanFromContext(ctx).IsRecording() {
			return next(ctx, command)
		}

		ctx, span, _ := Beneath(ctx, command.Name(),
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithAttributes(
				semconv.DBSystemNameRedis,
				semconv.DBOperationName(command.Name()),
			),
		)
		defer span.End()

		err := next(ctx, command)
		if !errors.Is(err, redis.Nil) {
			Fail(span, err)
		}

		return err
	}
}

func (Commands) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, commands []redis.Cmder) error {
		if !trace.SpanFromContext(ctx).IsRecording() {
			return next(ctx, commands)
		}

		ctx, span, _ := Beneath(ctx, pipelineOperation,
			trace.WithSpanKind(trace.SpanKindClient),
			trace.WithAttributes(
				semconv.DBSystemNameRedis,
				semconv.DBOperationName(pipelineOperation),
				semconv.DBOperationBatchSize(len(commands)),
			),
		)
		defer span.End()

		err := next(ctx, commands)
		if !errors.Is(err, redis.Nil) {
			Fail(span, err)
		}

		return err
	}
}
