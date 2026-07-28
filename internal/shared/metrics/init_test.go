package metrics

import (
	"context"
	"testing"
	"time"
)

func TestInitMetricsProvider(t *testing.T) {
	shutdown, err := InitMetricsProvider(context.Background(), "test-service")
	if err != nil {
		t.Fatalf("InitMetricsProvider: %v", err)
	}
	if shutdown == nil {
		t.Fatal("expected non-nil shutdown function")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_ = shutdown(ctx)
}

func TestInitMetricsProvider_ResourceError(t *testing.T) {
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "novalue")

	if _, err := InitMetricsProvider(context.Background(), "test-service"); err == nil {
		t.Fatal("expected error from malformed resource attributes")
	}
}
