package app

import (
	"context"
	"errors"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/deps"
	"gophprofile/internal/worker/config"
	"log/slog"
	"net/http"
)

// Option is a functional option for Bootstrap. Options are applied in order
// and the first one that reports an error aborts bootstrapping.
type Option = deps.Option[appDeps]

// WithDB injects an already opened database pool, so Bootstrap skips creating
// its own from the configured DSN. Useful in tests. It fails if db is nil.
func WithDB(db *conn.DB) Option {
	return func(d *appDeps) error {
		if db == nil {
			return errors.New("db is nil")
		}
		d.db = db
		return nil
	}
}

// WithLogger sets the logger used by the worker and its consumer instead of
// the default JSON logger created by Bootstrap. It fails if log is nil.
func WithLogger(log *slog.Logger) Option {
	return func(d *appDeps) error {
		if log == nil {
			return errors.New("logger is nil")
		}
		d.log = log
		return nil
	}
}

// WithMetricsServer injects the HTTP server exposing the Prometheus scrape
// endpoint, so Bootstrap skips building its own from the configured metrics
// address. Useful in tests and when binding a custom address. It fails if srv
// is nil.
func WithMetricsServer(srv *http.Server) Option {
	return func(d *appDeps) error {
		if srv == nil {
			return errors.New("metrics server is nil")
		}
		d.metricsServer = srv
		return nil
	}
}

// WithConfig loads the worker configuration from the environment and stores it
// on the dependencies. It is mandatory: Bootstrap refuses to run without it,
// because the database, broker and S3 settings come from there.
func WithConfig() Option {
	return func(d *appDeps) error {
		cfg := config.Load()
		if cfg == nil {
			return errors.New("config is nil")
		}
		d.cfg = cfg
		return nil
	}
}

// WithTracerShutdown registers the callback that flushes and stops the
// OpenTelemetry tracer provider; App.Shutdown invokes it. It fails if fn is nil.
func WithTracerShutdown(fn func(context.Context) error) Option {
	return func(d *appDeps) error {
		if fn == nil {
			return errors.New("tracer shutdown is nil")
		}
		d.shutdownTracer = fn
		return nil
	}
}

// WithLoggerShutdown registers the callback that flushes and stops the
// OpenTelemetry logger provider; App.Shutdown invokes it. It fails if fn is nil.
func WithLoggerShutdown(fn func(context.Context) error) Option {
	return func(d *appDeps) error {
		if fn == nil {
			return errors.New("logger shutdown is nil")
		}
		d.shutdownLogger = fn
		return nil
	}
}

// WithMetricsShutdown registers the callback that flushes and stops the
// OpenTelemetry meter provider; App.Shutdown invokes it. It fails if fn is nil.
func WithMetricsShutdown(fn func(context.Context) error) Option {
	return func(d *appDeps) error {
		if fn == nil {
			return errors.New("metrics shutdown is nil")
		}
		d.shutdownMetrics = fn
		return nil
	}
}
