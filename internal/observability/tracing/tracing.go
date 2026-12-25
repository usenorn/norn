package tracing

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/go-logr/logr"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
	"google.golang.org/grpc/grpclog"

	"github.com/usenorn/norn/internal/config"
)

const (
	scope                = "github.com/usenorn/norn"
	attributeValueLength = 4 << 10
)

var propagator = propagation.TraceContext{}

type Tracer struct {
	trace.Tracer

	enabled bool
}

func New(cfg config.Observability, app config.App, logger *slog.Logger) (*Tracer, func(), error) {
	if cfg.TracesEndpoint == "" {
		return Off(), func() {}, nil
	}

	report(logger)

	exporter, err := otlptracegrpc.New(
		context.Background(), otlptracegrpc.WithEndpointURL(cfg.TracesEndpoint),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("create trace exporter: %w", err)
	}

	described, err := resource.Merge(resource.Default(), resource.NewSchemaless(
		semconv.ServiceName(app.Name),
		semconv.ServiceVersion(app.Version),
		semconv.DeploymentEnvironmentNameKey.String(app.Env),
	))
	if err != nil {
		return nil, nil, fmt.Errorf("describe trace resource: %w", err)
	}

	limits := sdktrace.NewSpanLimits()
	limits.AttributeValueLengthLimit = attributeValueLength

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(described),
		sdktrace.WithRawSpanLimits(limits),
		sdktrace.WithSampler(sampler(cfg.TracesRatio)),
	)

	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), cfg.TracesFlushTimeout)
		defer cancel()

		if err := provider.Shutdown(ctx); err != nil {
			logger.Warn("flushing traces failed", "error", err.Error())
		}
	}

	return From(provider), cleanup, nil
}

func From(provider trace.TracerProvider) *Tracer {
	return &Tracer{Tracer: provider.Tracer(scope), enabled: true}
}

func Off() *Tracer {
	return &Tracer{Tracer: noop.NewTracerProvider().Tracer(scope)}
}

func (t *Tracer) Enabled() bool {
	return t.enabled
}

func (t *Tracer) Join(
	ctx context.Context,
	carrier propagation.TextMapCarrier,
	name string,
	options ...trace.SpanStartOption,
) (context.Context, trace.Span) {
	return t.Start(propagator.Extract(ctx, carrier), name, options...)
}

func Carry(ctx context.Context, carrier propagation.TextMapCarrier) {
	propagator.Inject(ctx, carrier)
}

func Beneath(
	ctx context.Context,
	name string,
	options ...trace.SpanStartOption,
) (context.Context, trace.Span, bool) {
	parent := trace.SpanFromContext(ctx)
	if !parent.IsRecording() {
		return ctx, parent, false
	}

	started, span := parent.TracerProvider().Tracer(scope).Start(ctx, name, options...)

	return started, span, true
}

func Detach(ctx context.Context) context.Context {
	return trace.ContextWithSpanContext(ctx, trace.SpanContextFromContext(ctx))
}

func sampler(ratio float64) sdktrace.Sampler {
	sampled := sdktrace.TraceIDRatioBased(ratio)

	return sdktrace.ParentBased(sampled, sdktrace.WithRemoteParentSampled(sampled))
}

func report(logger *slog.Logger) {
	otel.SetLogger(logr.FromSlogHandler(logger.Handler()))
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		logger.Warn("exporting traces failed", "error", err.Error())
	}))
	grpclog.SetLoggerV2(grpclog.NewLoggerV2(io.Discard, io.Discard, io.Discard))
}
