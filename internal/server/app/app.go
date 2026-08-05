// Package app assembles the avatar service: it builds every runtime dependency
// (logger, database, S3 storage, message broker, HTTP router) from configuration,
// runs the schema migrations and exposes the resulting HTTP server through a
// single App value with a start and a graceful-shutdown entry point.
package app

import (
	"context"
	"errors"
	"fmt"
	"gophprofile/internal/shared/deps"
	"net/http"

	"golang.org/x/sync/errgroup"
)

const (
	labelApp = "APP"
)

// App owns the assembled application: the configured HTTP server and every
// dependency created during bootstrap. It is created by Bootstrap and must be
// released with Shutdown once Start returns.
type App struct {
	deps    *appDeps
	server  *http.Server
	metrics *http.Server
}

// Bootstrap builds a ready-to-run App from the given options.
//
// It applies the options, then fills in whatever was not supplied: logger,
// database pool, S3 client and message broker are created from configuration
// when absent. Afterwards it runs the database migrations and constructs the
// HTTP server with its routes.
//
// Configuration is mandatory: without WithConfig the call fails with an error
// telling the caller to pass it. Any failure while opening the database,
// connecting to the broker, migrating the schema or building the server is
// returned wrapped, and no App is created — nothing needs to be closed by the
// caller in that case. Bootstrap only prepares the server, it does not listen
// on the network; call Start for that.
func Bootstrap(opts ...Option) (_ *App, err error) {
	d := &appDeps{}
	if err = deps.Apply(d, opts...); err != nil {
		return nil, err
	}
	if d.cfg == nil {
		return nil, errors.New("config is required (WithArgs)")
	}
	d.checkAndSetLogger()
	err = d.checkAndSetDB()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database:%w", err)
	}
	d.checkAndSetS3()
	err = d.checkAndSetBroker()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize broker:%w", err)
	}
	if err = d.migrate(); err != nil {
		return nil, fmt.Errorf("failed execute migrations:%w", err)
	}
	d.checkAndSetMetricsServer()
	server, errS := d.initServer()
	if errS != nil {
		return nil, fmt.Errorf("failed to initialize server:%w", errS)
	}
	return &App{deps: d, server: server, metrics: d.metricsServer}, nil

}

// Start serves HTTP requests on the configured address and, alongside it, the
// Prometheus scrape endpoint on the metrics address. It blocks until both
// listeners stop. A shutdown triggered through Shutdown is not an error and
// yields nil; any other listen or serve failure is returned as is, and the
// first such failure ends Start even if the other listener is still running.
func (a *App) Start() error {
	g := errgroup.Group{}
	g.Go(func() error {
		return serve(a.server)
	})
	if a.metrics != nil {
		g.Go(func() error {
			return serve(a.metrics)
		})
	}
	return g.Wait()
}

func serve(srv *http.Server) error {
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Shutdown releases every resource held by the application: it gracefully stops
// the HTTP server, closes the message broker and the database pool, and flushes
// the OpenTelemetry tracer, logger and metrics providers.
//
// Every step is attempted even if an earlier one fails; the collected errors are
// combined with errors.Join, so the result may wrap several failures at once and
// is nil only when the whole teardown succeeded. The context bounds the
// graceful part: once it expires, in-flight requests are dropped and the
// remaining providers are shut down immediately.
func (a *App) Shutdown(ctx context.Context) error {
	var errs []error
	if a.server != nil {
		if err := a.server.Shutdown(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	if a.metrics != nil {
		if err := a.metrics.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("metrics endpoint shutdown: %w", err))
		}
	}
	if a.deps.broker != nil {
		if err := a.deps.broker.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if a.deps.db != nil {
		if err := a.deps.db.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if a.deps.shutdownTracer != nil {
		if err := a.deps.shutdownTracer(ctx); err != nil {
			errs = append(errs, fmt.Errorf("tracer shutdown: %w", err))
		}
	}
	if a.deps.shutdownLogger != nil {
		if err := a.deps.shutdownLogger(ctx); err != nil {
			errs = append(errs, fmt.Errorf("logger shutdown: %w", err))
		}
	}
	if a.deps.shutdownMetrics != nil {
		if err := a.deps.shutdownMetrics(ctx); err != nil {
			errs = append(errs, fmt.Errorf("metrics shutdown: %w", err))
		}
	}
	return errors.Join(errs...)
}
