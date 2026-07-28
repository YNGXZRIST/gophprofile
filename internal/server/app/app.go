package app

import (
	"context"
	"errors"
	"fmt"
	"gophprofile/internal/shared/deps"
	"net/http"
)

const (
	labelApp = "APP"
)

type App struct {
	deps   *appDeps
	server *http.Server
}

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
	server, errS := d.initServer()
	if errS != nil {
		return nil, fmt.Errorf("failed to initialize server:%w", errS)
	}
	return &App{deps: d, server: server}, nil

}
func (a *App) Start() error {
	if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
func (a *App) Shutdown(ctx context.Context) error {
	var errs []error
	if a.server != nil {
		if err := a.server.Shutdown(ctx); err != nil {
			errs = append(errs, err)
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
