package logger

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/trace"
)

// Error is the conventional attribute key used across the project when
// attaching an error value to a log record.
const Error = "error"

// TraceHandler decorates any slog.Handler so that records logged with a context
// carrying an active span are correlated with that trace. It delegates all
// other behaviour, including level filtering, to the embedded handler.
type TraceHandler struct {
	slog.Handler
}

// Handle enriches the record with trace_id and span_id attributes when ctx
// carries a valid span context, then passes it to the wrapped handler. Records
// logged without a span are forwarded unchanged.
func (h *TraceHandler) Handle(ctx context.Context, rec slog.Record) error {
	if sc := trace.SpanFromContext(ctx).SpanContext(); sc.IsValid() {
		rec.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	return h.Handler.Handle(ctx, rec)
}

// WithAttrs returns a new TraceHandler whose wrapped handler carries attrs,
// preserving trace correlation for derived loggers. The receiver is unchanged.
func (h *TraceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &TraceHandler{Handler: h.Handler.WithAttrs(attrs)}
}

// WithGroup returns a new TraceHandler that nests subsequent attributes under
// the named group, preserving trace correlation. The receiver is unchanged.
func (h *TraceHandler) WithGroup(name string) slog.Handler {
	return &TraceHandler{Handler: h.Handler.WithGroup(name)}
}
