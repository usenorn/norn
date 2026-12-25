package tracing

import (
	"net/http"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
)

type Transport struct {
	Inner   http.RoundTripper
	Carries bool
}

func (t *Transport) inner() http.RoundTripper {
	if t.Inner == nil {
		return http.DefaultTransport
	}

	return t.Inner
}

func (t *Transport) RoundTrip(request *http.Request) (*http.Response, error) {
	if !trace.SpanFromContext(request.Context()).IsRecording() {
		return t.inner().RoundTrip(request)
	}

	ctx, span, _ := Beneath(request.Context(), request.Method,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			semconv.HTTPRequestMethodKey.String(request.Method),
			semconv.ServerAddress(request.URL.Hostname()),
		),
	)
	defer span.End()

	traced := request.WithContext(ctx)

	if t.Carries {
		traced.Header = request.Header.Clone()
		Carry(ctx, propagation.HeaderCarrier(traced.Header))
	}

	response, err := t.inner().RoundTrip(traced)
	if err != nil {
		Fail(span, err)

		return nil, err
	}

	span.SetAttributes(semconv.HTTPResponseStatusCode(response.StatusCode))

	if response.StatusCode >= http.StatusBadRequest {
		span.SetStatus(codes.Error, "")
	}

	return response, nil
}
