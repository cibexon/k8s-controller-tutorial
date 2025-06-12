package telemetry

import (
	"context"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
)

var tracerName = "k8s-controller-tutorial/api"

// InitTracer sets up OpenTelemetry with a stdout exporter for local development.
// Only enables tracing if logLevel is "trace".
func InitTracer(logLevel string) func(context.Context) error {
	if logLevel != "trace" {
		otel.SetTracerProvider(sdktrace.NewTracerProvider())
		return func(ctx context.Context) error { return nil }
	}
	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		log.Fatalf("failed to initialize stdouttrace exporter: %v", err)
	}
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName("k8s-controller-tutorial"),
		)),
	)
	otel.SetTracerProvider(provider)
	return provider.Shutdown
}

// Tracer returns the API tracer.
func Tracer() trace.Tracer {
	return otel.Tracer(tracerName)
}
