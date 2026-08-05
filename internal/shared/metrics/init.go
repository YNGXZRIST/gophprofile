// Package metrics sets up the OpenTelemetry meter provider that exports
// application metrics over OTLP.
package metrics

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	promexporter "go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

// InitMetricsProvider builds a metric pipeline for serviceName with two
// readers: an OTLP/gRPC one that pushes readings every two seconds, and a
// Prometheus one that exposes the same instruments for scraping through
// Handler. It returns a shutdown function performing a final flush. The
// resource is enriched with process, host and OS attributes plus anything set
// through the OTEL_* environment variables.
//
// As a side effect it installs the provider globally via otel.SetMeterProvider,
// so instruments obtained from otel.Meter anywhere in the process start
// recording. It returns an error if either exporter or the resource cannot be
// created. The caller must invoke the returned shutdown function before exiting.
func InitMetricsProvider(ctx context.Context, serviceName string) (func(context.Context) error, error) {
	exporter, err := otlpmetricgrpc.New(ctx)

	if err != nil {
		return nil, fmt.Errorf("create OTLP metric exporter: %w", err)
	}

	promReader, err := promexporter.New(
		promexporter.WithRegisterer(registry),
		promexporter.WithoutCounterSuffixes(),
	)
	if err != nil {
		return nil, fmt.Errorf("create Prometheus metric exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithFromEnv(),
		resource.WithProcess(),
		resource.WithTelemetrySDK(),
		resource.WithHost(),
		resource.WithOS(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	meterProvider := metric.NewMeterProvider(
		metric.WithResource(res),
		metric.WithReader(
			metric.NewPeriodicReader(
				exporter,
				metric.WithInterval(2*time.Second),
			),
		),
		metric.WithReader(promReader),
	)
	otel.SetMeterProvider(meterProvider)
	return meterProvider.Shutdown, nil
}
