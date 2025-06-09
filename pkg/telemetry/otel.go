package telemetry

import (
	"context"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

var tracerName = "k8s-controller-tutorial/api"

// InitTracer sets up OpenTelemetry with a stdout exporter for local development.
func InitTracer() func(context.Context) error {
	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		log.Fatalf("failed to initialize stdouttrace exporter: %v", err)
	}
	provider := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(resource.NewWithAttributes(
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
