package logger

import (
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"go.opentelemetry.io/otel/trace"
)

func TestTraceHandler_NoSpan(t *testing.T) {
	var buf bytes.Buffer
	l := slog.New(&TraceHandler{Handler: slog.NewTextHandler(&buf, nil)})

	l.InfoContext(context.Background(), "hello")

	if buf.Len() == 0 {
		t.Fatal("expected log output")
	}
	if bytes.Contains(buf.Bytes(), []byte("trace_id")) {
		t.Fatal("did not expect trace_id without a span")
	}
}

func TestTraceHandler_WithSpan(t *testing.T) {
	var buf bytes.Buffer
	l := slog.New(&TraceHandler{Handler: slog.NewTextHandler(&buf, nil)})

	tid, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	if err != nil {
		t.Fatalf("trace id: %v", err)
	}
	sid, err := trace.SpanIDFromHex("0102030405060708")
	if err != nil {
		t.Fatalf("span id: %v", err)
	}
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    tid,
		SpanID:     sid,
		TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)

	l.InfoContext(ctx, "hello")

	if !bytes.Contains(buf.Bytes(), []byte("trace_id")) {
		t.Fatalf("expected trace_id in output, got %q", buf.String())
	}
	if !bytes.Contains(buf.Bytes(), []byte("span_id")) {
		t.Fatalf("expected span_id in output, got %q", buf.String())
	}
}

func TestTraceHandler_WithAttrsAndGroup(t *testing.T) {
	var buf bytes.Buffer
	l := slog.New(&TraceHandler{Handler: slog.NewTextHandler(&buf, nil)}).
		With("component", "test").
		WithGroup("group")

	l.Info("hello", "key", "value")

	if buf.Len() == 0 {
		t.Fatal("expected log output")
	}
}

func TestInitLoggerProvider(t *testing.T) {
	l, shutdown, err := InitLoggerProvider(context.Background(), "test-service")
	if err != nil {
		t.Fatalf("InitLoggerProvider: %v", err)
	}
	if l == nil {
		t.Fatal("expected non-nil logger")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_ = shutdown(ctx)
}
