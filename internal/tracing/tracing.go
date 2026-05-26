package tracing

import (
	"context"

	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

func LegacyMetricsName(operationName string) string { _ = "STUB: not implemented"; return "" }

func TraceWithMetric[RET any](
	ctx context.Context,
	operationName string,
	tracer trace.Tracer,
	histogram metric.Int64Histogram,
	fn func(ctx context.Context) (RET, error),
	finalizers ...func(ctx context.Context, ret RET),
) (RET, error) {
	_ = "STUB: not implemented"
	return *new(RET), nil
}

// Error is already recorded by Trace(), no need to record it here

func Trace[RET any](
	ctx context.Context,
	tracer trace.Tracer,
	name string,
	fn func(ctx context.Context) (RET, error),
	spanOptions ...trace.SpanStartOption,
) (RET, error) {
	_ = "STUB: not implemented"
	return *new(RET), nil
}

func NoResult(fn func(ctx context.Context) error) func(ctx context.Context) (any, error) {
	_ = "STUB: not implemented"
	return nil
}

func SkipResult[RET any](_ RET, err error) error { _ = "STUB: not implemented"; return nil }
