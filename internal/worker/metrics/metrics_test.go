package metrics

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

func TestTasksProcessedRegistered(t *testing.T) {
	if TasksProcessed == nil {
		t.Fatal("TasksProcessed is nil")
	}
	TasksProcessed.Add(context.Background(), 1)
}

func TestNewInt64Counter_HandleError(t *testing.T) {
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(sdkmetric.NewManualReader()))
	otel.SetMeterProvider(provider)

	if c := newInt64Counter("", "invalid name"); c == nil {
		t.Fatal("expected non-nil counter even on error")
	}
}
