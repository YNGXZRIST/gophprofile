package metrics

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

func TestCountersRegistered(t *testing.T) {
	if TotalAvatarsUpload == nil {
		t.Fatal("TotalAvatarsUpload is nil")
	}
	if UploadDuration == nil {
		t.Fatal("UploadDuration is nil")
	}
	ctx := context.Background()
	TotalAvatarsUpload.Add(ctx, 1)
	UploadDuration.Record(ctx, 0.42)
}

func TestNewCounters_HandleError(t *testing.T) {
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(sdkmetric.NewManualReader()))
	otel.SetMeterProvider(provider)

	if c := newInt64Counter("", "invalid name"); c == nil {
		t.Fatal("expected non-nil counter even on error")
	}
	if h := newFloat64Histogram("", "invalid name"); h == nil {
		t.Fatal("expected non-nil histogram even on error")
	}
}
