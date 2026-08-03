// Package tracer sets up the OpenTelemetry tracer provider and context
// propagation used for distributed tracing across the services.
package tracer

import (
	"context"
	"fmt"
	"gophprofile/internal/shared/env"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

// InitTracerProvider builds an OTLP/gRPC trace pipeline for serviceName with a
// batching span processor and an always-on sampler, and returns a shutdown
// function that flushes pending spans.
//
// As a side effect it installs the provider globally via otel.SetTracerProvider
// and sets the global propagator to W3C trace context plus baggage, so spans
// created anywhere in the process are exported and trace context crosses
// service boundaries.
//
// It returns an error if the exporter or the resource cannot be created. The
// caller must invoke the returned shutdown function before exiting, otherwise
// buffered spans are lost.
func InitTracerProvider(ctx context.Context, serviceName string) (func(context.Context) error, error) {
	exporter, err := otlptracegrpc.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("create OTLP trace exporter: %w", err)
	}
	res, err := resource.New(ctx,
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
			semconv.ServiceVersionKey.String(env.Version),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithBatcher(exporter),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	otel.SetTracerProvider(tracerProvider)

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tracerProvider.Shutdown, nil
}
