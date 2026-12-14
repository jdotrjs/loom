package tracing

import (
	"context"
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type Span struct {
	trace.Span
}

func (s Span) SetBool(name string, val bool) Span {
	s.SetAttributes(attribute.Bool(name, val))
	return s
}

func (s Span) SetString(name string, val string) Span {
	s.SetAttributes(attribute.String(name, val))
	return s
}

func (s Span) SetInt(name string, val int) Span {
	s.SetAttributes(attribute.Int(name, val))
	return s
}

func (s Span) SetInt64(name string, val int64) Span {
	s.SetAttributes(attribute.Int64(name, val))
	return s
}

func (s Span) RecordError(err error, opts ...trace.EventOption) error {
	s.Span.RecordError(err, opts...)
	return err
}

func SpanFromContext(ctx context.Context) Span {
	otelSpan := trace.SpanFromContext(ctx)
	return Span{otelSpan}
}

func (s Span) EndWithErr(err error) {
	s.RecordError(err)
	s.End()
}

func Start(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, Span) {
	tracer := otel.Tracer("")

	opts := []trace.SpanStartOption{}
	if len(attrs) > 0 {
		opts = append(opts, trace.WithAttributes(attrs...))
	}
	ctx, span := tracer.Start(ctx, name, opts...)

	return ctx, Span{span}
}

func StartUnwindable(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, Span, func() (context.Context, *Span)) {
	ogSpan := SpanFromContext(ctx)
	ctx, span := Start(ctx, name, attrs...)
	return ctx, span, func() (context.Context, *Span) {
		if ogSpan.Span == nil {
			return ctx, nil
		}
		ctx = trace.ContextWithSpan(ctx, ogSpan.Span)
		return ctx, &ogSpan
	}
}

// AddSpanAttributes adds custom attributes to the current span in context.
func AddnAttributes(ctx context.Context, attrs ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	if span.IsRecording() {
		span.SetAttributes(attrs...)
	}
}

// RecordError records an error on the current span.
func RecordError(ctx context.Context, err error) error {
	span := trace.SpanFromContext(ctx)
	if span.IsRecording() {
		span.RecordError(err)
	}
	return err
}

// BasicMiddleware installs the most coarse middleware to start a trace collecting
// rudimentary HTTP client & request attributes
func BasicMiddleware(serviceName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return otelhttp.NewHandler(
			next,
			serviceName,
			otelhttp.WithSpanNameFormatter(func(operation string, r *http.Request) string { return r.Method + " " + r.URL.Path }),
			otelhttp.WithMeterProvider(otel.GetMeterProvider()))
	}
}
