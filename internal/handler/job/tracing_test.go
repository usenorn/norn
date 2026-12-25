package job_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/hibiken/asynq"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/handler/job"
	"github.com/usenorn/norn/internal/observability/tracing"
)

func TestAJobContinuesTheTraceThatEnqueuedIt(t *testing.T) {
	const enqueued = "4bf92f3577b34da6a3ce929d0e0e4736"

	recorder := tracetest.NewSpanRecorder()
	tracer := tracing.From(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	refused := errors.New("mail to ada@example.com was refused")

	mux := asynq.NewServeMux()
	mux.Use(job.Traced(tracer))
	mux.HandleFunc(entity.TaskTypeSignInCode, func(context.Context, *asynq.Task) error { return refused })

	task := asynq.NewTaskWithHeaders(entity.TaskTypeSignInCode, []byte(`{"code":"123456"}`), map[string]string{
		"traceparent": "00-" + enqueued + "-00f067aa0ba902b7-01",
	})

	if err := mux.ProcessTask(t.Context(), task); !errors.Is(err, refused) {
		t.Fatalf("the job answered %v, want its own failure", err)
	}

	ended := recorder.Ended()
	if len(ended) != 1 {
		t.Fatalf("%d spans ended, want one", len(ended))
	}

	span := ended[0]
	if span.Name() != entity.TaskTypeSignInCode || span.SpanContext().TraceID().String() != enqueued {
		t.Errorf("the span is %s in trace %s", span.Name(), span.SpanContext().TraceID())
	}

	seen := fmt.Sprint(span.Attributes(), span.Events(), span.Status())
	if strings.Contains(seen, "ada@example.com") || strings.Contains(seen, "123456") {
		t.Errorf("the span carries what the job was given: %s", seen)
	}
}
