package app

import (
	"context"
	"errors"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/deps"
	"gophprofile/internal/worker/config"
	"log/slog"
)

type Option = deps.Option[appDeps]

func WithDB(db *conn.DB) Option {
	return func(d *appDeps) error {
		if db == nil {
			return errors.New("db is nil")
		}
		d.db = db
		return nil
	}
}

func WithLogger(log *slog.Logger) Option {
	return func(d *appDeps) error {
		if log == nil {
			return errors.New("logger is nil")
		}
		d.log = log
		return nil
	}
}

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
func WithTracerShutdown(fn func(context.Context) error) Option {
	return func(d *appDeps) error {
		if fn == nil {
			return errors.New("tracer shutdown is nil")
		}
		d.shutdownTracer = fn
		return nil
	}
}
func WithLoggerShutdown(fn func(context.Context) error) Option {
	return func(d *appDeps) error {
		if fn == nil {
			return errors.New("logger shutdown is nil")
		}
		d.shutdownLogger = fn
		return nil
	}
}
func WithMetricsShutdown(fn func(context.Context) error) Option {
	return func(d *appDeps) error {
		if fn == nil {
			return errors.New("metrics shutdown is nil")
		}
		d.shutdownMetrics = fn
		return nil
	}
}
