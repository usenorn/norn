package middleware

import (
	"net/http"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/observability/tracing"
)

const traceIDKey = "trace_id"

func Tracing(tracer *tracing.Tracer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if !tracer.Enabled() {
			return next
		}

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			method := methodLabel(r.Method)

			ctx, span := tracer.Join(
				r.Context(), propagation.HeaderCarrier(r.Header), method,
				trace.WithSpanKind(trace.SpanKindServer),
				trace.WithAttributes(semconv.HTTPRequestMethodKey.String(method)),
			)
			defer span.End()

			ctx = logging.With(ctx, traceIDKey, span.SpanContext().TraceID().String())
			recorder := &statusWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(recorder, r.WithContext(ctx))

			if !span.IsRecording() {
				return
			}

			route := routePattern(r)

			span.SetName(method + " " + route)
			span.SetAttributes(semconv.HTTPResponseStatusCode(recorder.status))

			if route != unroutedPattern {
				span.SetAttributes(semconv.HTTPRoute(route))
			}

			if recorder.status >= http.StatusInternalServerError {
				span.SetStatus(codes.Error, "")
			}
		})
	}
}

func Untraced(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(tracing.Detach(r.Context())))
	})
}
