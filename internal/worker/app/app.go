// Package app wires and runs the worker process: it builds the shared
// dependencies (database, S3, RabbitMQ, telemetry), declares the queues it
// needs, and drives the outbox publisher together with the event consumer.
package app

import (
	"context"
	"errors"
	"fmt"
	"gophprofile/internal/shared/deps"
	"gophprofile/internal/worker/consumer"
	"gophprofile/internal/worker/publisher"
	"net/http"
	"sync"
)

const (
	labelApp = "WORKER"
)

// App owns the running worker: its resolved dependencies, the outbox
// publisher and the queue consumer. Create it with Bootstrap, run it with
// Start and release its resources with Shutdown.
type App struct {
	deps      *appDeps
	publisher *publisher.Publisher
	consumer  *consumer.Consumer
	metrics   *http.Server
}

// Bootstrap builds an App from the given options. Dependencies that were not
// supplied explicitly are created from the configuration: logger, database
// pool, S3 client and message broker, after which the worker queues are
// declared and the repositories initialized. It returns an error if WithConfig
// was not passed, if any option is invalid, or if a dependency or queue
// declaration fails; on error no resources are left open for the caller.
func Bootstrap(opts ...Option) (_ *App, err error) {
	d := &appDeps{}
	if err = deps.Apply(d, opts...); err != nil {
		return nil, err
	}
	if d.cfg == nil {
		return nil, errors.New("config is required (WithConfig)")
	}
	d.checkAndSetLogger()
	if err = d.checkAndSetDB(); err != nil {
		return nil, fmt.Errorf("failed to initialize database:%w", err)
	}
	d.checkAndSetS3()
	if err = d.checkAndSetBroker(); err != nil {
		return nil, fmt.Errorf("failed to initialize broker:%w", err)
	}
	if err = d.declareQueues(); err != nil {
		return nil, fmt.Errorf("failed to declare queues:%w", err)
	}
	d.initRepos()
	d.checkAndSetMetricsServer()

	return &App{
		deps:      d,
		publisher: d.initPublisher(),
		consumer:  d.initConsumer(),
		metrics:   d.metricsServer,
	}, nil
}

// Start runs the outbox publisher and the queue consumer concurrently and
// blocks until both have stopped. Both share ctx, so cancelling it (typically
// on SIGTERM, SIGINT or SIGQUIT) makes them finish the message in flight and
// return, after which Start unblocks. It does not release any resources —
// call Shutdown afterwards.
func (a *App) Start(ctx context.Context) {
	wg := sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		a.publisher.Run(ctx)
	}()
	go func() {
		defer wg.Done()
		a.consumer.Run(ctx)
	}()
	if a.metrics != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := a.metrics.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				a.deps.log.Error("metrics endpoint stopped", "error", err)
			}
		}()
	}

	wg.Wait()
}

// Shutdown releases everything the App holds: the broker connection, the
// database pool and the OpenTelemetry tracer, logger and metrics providers,
// which are flushed within ctx. Every step is attempted even if an earlier one
// failed, and all failures are returned joined via errors.Join; nil means a
// clean shutdown. Call it after Start has returned.
func (a *App) Shutdown(ctx context.Context) error {
	var errs []error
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
			errs = append(errs, err)
		}
	}
	if a.deps.shutdownLogger != nil {
		if err := a.deps.shutdownLogger(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	if a.deps.shutdownMetrics != nil {
		if err := a.deps.shutdownMetrics(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
