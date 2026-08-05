package app

import (
	"context"
	"errors"
	"gophprofile/internal/server/config"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/deps"
	"log/slog"
	"net/http"
)

// Option customises the dependencies Bootstrap uses to assemble the App.
// Options are applied in order and an option that rejects its argument aborts
// the bootstrap with that error.
type Option = deps.Option[appDeps]

// WithDB injects an already open database pool, which is convenient for tests
// and for sharing a pool between components. Without it Bootstrap opens its own
// pool from the configured DSN and closes it on Shutdown. Passing a nil pool is
// rejected with an error.
func WithDB(db *conn.DB) Option {
	return func(d *appDeps) error {
		if db == nil {
			return errors.New("db is nil")
		}
		d.db = db
		return nil
	}
}

// WithLogger sets the logger shared by the handlers and services. Without it
// Bootstrap falls back to a JSON logger writing to stdout and enriching records
// with trace identifiers. Passing a nil logger is rejected with an error.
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
// endpoint, which is convenient for tests and for binding it to a custom
// address or handler. Without it Bootstrap builds its own server listening on
// the configured metrics address. Passing a nil server is rejected with an
// error.
func WithMetricsServer(srv *http.Server) Option {
	return func(d *appDeps) error {
		if srv == nil {
			return errors.New("metrics server is nil")
		}
		d.metricsServer = srv
		return nil
	}
}

// WithConfig loads the configuration from the environment as a side effect of
// being applied, so it reads the process environment at bootstrap time. This
// option is mandatory: Bootstrap refuses to continue when no configuration was
// provided, since the server address, database DSN, broker URL and S3 settings
// all come from it. It fails if the loader returns nothing.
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

// WithTracerShutdown registers the flush function of the OpenTelemetry tracer
// provider owned by the caller, so that Shutdown can drain pending spans.
// Without it the tracer is simply left untouched on teardown and buffered spans
// may be lost. Passing a nil function is rejected with an error.
func WithTracerShutdown(fn func(context.Context) error) Option {
	return func(d *appDeps) error {
		if fn == nil {
			return errors.New("tracer shutdown is nil")
		}
		d.shutdownTracer = fn
		return nil
	}
}

// WithLoggerShutdown registers the flush function of the OpenTelemetry logger
// provider owned by the caller, so that Shutdown can drain buffered log records.
// Without it the provider is left untouched on teardown and pending records may
// be lost. Passing a nil function is rejected with an error.
func WithLoggerShutdown(fn func(context.Context) error) Option {
	return func(d *appDeps) error {
		if fn == nil {
			return errors.New("logger shutdown is nil")
		}
		d.shutdownLogger = fn
		return nil
	}
}

// WithMetricsShutdown registers the flush function of the OpenTelemetry meter
// provider owned by the caller, so that Shutdown can export the last collected
// measurements. Without it the provider is left untouched on teardown and the
// final metrics may never be exported. Passing a nil function is rejected with
// an error.
func WithMetricsShutdown(fn func(context.Context) error) Option {
	return func(d *appDeps) error {
		if fn == nil {
			return errors.New("metrics shutdown is nil")
		}
		d.shutdownMetrics = fn
		return nil
	}
}
