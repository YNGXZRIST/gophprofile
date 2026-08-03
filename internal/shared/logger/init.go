// Package logger wires structured logging to OpenTelemetry, exporting records
// over OTLP and correlating them with the active trace.
package logger

import (
	"context"
	"fmt"
	"gophprofile/internal/shared/env"
	"log/slog"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

// InitLoggerProvider builds an OTLP/gRPC log pipeline for serviceName and
// returns the resulting logger together with a shutdown function that flushes
// the batch processor. The exporter endpoint and extra resource attributes are
// taken from the standard OTEL_* environment variables.
//
// As a side effect it installs the logger as the process-wide slog default via
// slog.SetDefault. Since Go 1.21 that also redirects the standard log package
// through this handler, so log.Printf output is exported over OTLP as well.
//
// It returns an error if the exporter or the resource cannot be created. The
// caller must invoke the returned shutdown function before exiting, otherwise
// buffered records are lost.
func InitLoggerProvider(ctx context.Context, serviceName string) (*slog.Logger, func(context.Context) error, error) {
	exporter, err := otlploggrpc.New(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("create OTLP log exporter: %w", err)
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
		return nil, nil, fmt.Errorf("create resource: %w", err)
	}
	loggerProvider := sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
	)
	handler := otelslog.NewHandler(
		serviceName,
		otelslog.WithLoggerProvider(loggerProvider),
	)
	logger := slog.New(handler)
	slog.SetDefault(logger)
	return logger, loggerProvider.Shutdown, nil
}
