package telemetry

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/sdk/resource"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

func Setup(serviceName string) (shutdown func(context.Context) error) {
	res := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(serviceName),
	)

	// Logging pipeline
	logExporter := newConsoleExporter()
	logProcessor := sdklog.NewSimpleProcessor(logExporter)
	logProvider := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(logProcessor),
		sdklog.WithResource(res),
	)
	global.SetLoggerProvider(logProvider)

	// Tracing pipeline（noop exporter：span 產生真實 trace_id/span_id，但不輸出）
	traceProvider := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(traceProvider)

	return func(ctx context.Context) error {
		_ = traceProvider.Shutdown(ctx)
		return logProvider.Shutdown(ctx)
	}
}
