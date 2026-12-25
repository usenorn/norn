package middleware_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/usenorn/norn/internal/handler/http/middleware"
	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/observability/tracing"
)

const (
	callersTrace = "4bf92f3577b34da6a3ce929d0e0e4736"
	secretPart   = "s3cr3t-value"
)

func TestARequestIsNamedByItsRouteAndJoinsItsCallersTrace(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	tracer := tracing.From(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))

	var lines bytes.Buffer

	router := chi.NewRouter()
	router.Use(middleware.Tracing(tracer), middleware.Recovery, middleware.AccessLog)
	router.Get("/v1/blobs/upload/{grant}", func(http.ResponseWriter, *http.Request) { panic("broken") })

	request := httptest.NewRequest(http.MethodGet, "/v1/blobs/upload/"+secretPart+"?s="+secretPart, nil)
	request = request.WithContext(logging.Into(t.Context(), slog.New(slog.NewJSONHandler(&lines, nil))))
	request.Header.Set("Traceparent", "00-"+callersTrace+"-00f067aa0ba902b7-01")
	request.Header.Set("Cookie", "norn_session_a="+secretPart)
	request.Header.Set("Authorization", "Bearer "+secretPart)

	router.ServeHTTP(httptest.NewRecorder(), request)

	ended := recorder.Ended()
	if len(ended) != 1 {
		t.Fatalf("%d spans ended, want one", len(ended))
	}

	span := ended[0]
	seen := fmt.Sprint(span.Name(), span.Attributes(), span.Events(), span.Status())

	if span.Name() != "GET /v1/blobs/upload/{grant}" || span.SpanContext().TraceID().String() != callersTrace {
		t.Errorf("the span is %s in trace %s", span.Name(), span.SpanContext().TraceID())
	}

	if !strings.Contains(seen, "500") || strings.Contains(seen, secretPart) {
		t.Errorf("the span says %s", seen)
	}

	if !strings.Contains(lines.String(), `"trace_id":"`+callersTrace+`"`) {
		t.Errorf("the log lines do not name the trace: %s", lines.String())
	}
}

func TestTracingAddsNothingToARequestWhenItIsOff(t *testing.T) {
	served := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})

	if wrapped := middleware.Tracing(tracing.Off())(served); reflect.ValueOf(wrapped).Pointer() != reflect.ValueOf(served).Pointer() {
		t.Fatal("the handler was wrapped though tracing is off")
	}
}
