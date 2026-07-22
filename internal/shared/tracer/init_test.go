package tracer

import (
	"context"
	"testing"
	"time"
)

func TestInitTracerProvider(t *testing.T) {
	shutdown, err := InitTracerProvider(context.Background(), "test-service")
	if err != nil {
		t.Fatalf("InitTracerProvider: %v", err)
	}
	if shutdown == nil {
		t.Fatal("expected non-nil shutdown function")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_ = shutdown(ctx)
}
