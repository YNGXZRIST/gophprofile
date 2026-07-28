package app

import (
	"context"
	"errors"
	"fmt"
	"gophprofile/internal/shared/deps"
	"gophprofile/internal/worker/consumer"
	"gophprofile/internal/worker/publisher"
	"sync"
)

const (
	labelApp = "WORKER"
)

type App struct {
	deps      *appDeps
	publisher *publisher.Publisher
	consumer  *consumer.Consumer
}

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

	return &App{deps: d, publisher: d.initPublisher(), consumer: d.initConsumer()}, nil
}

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

	wg.Wait()
}

func (a *App) Shutdown(ctx context.Context) error {
	var errs []error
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
