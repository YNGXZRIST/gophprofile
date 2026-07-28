package main

import (
	"context"
	"fmt"
	"gophprofile/internal/server/app"
	"gophprofile/internal/shared/env"
	"gophprofile/internal/shared/logger"
	"gophprofile/internal/shared/metrics"
	"gophprofile/internal/shared/tracer"
	"log"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer stop()
	a, err := buildApp(ctx)
	if err != nil {
		log.Fatal(err)
	}
	g, gCtx := errgroup.WithContext(ctx)
	g.Go(func() error {
		return a.Start()
	})
	g.Go(func() error {
		<-gCtx.Done()
		log.Println("shutting down application...")
		ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if errShutdown := a.Shutdown(ctxShutdown); errShutdown != nil {
			return fmt.Errorf("shutdown: %w", errShutdown)
		}

		log.Println("application stopped")
		return nil
	})
	if errW := g.Wait(); errW != nil {
		log.Fatal(errW)
	}

}

func buildApp(ctx context.Context) (*app.App, error) {
	serviceName := env.Get(env.OtelServiceName, env.ServiceNameServer)
	shutdownTracer, err := tracer.InitTracerProvider(ctx, serviceName)
	if err != nil {
		return nil, fmt.Errorf("init tracer: %w", err)
	}
	lgr, shutdownLogger, errL := logger.InitLoggerProvider(ctx, serviceName)
	if errL != nil {
		return nil, fmt.Errorf("init logger: %w", errL)
	}
	shutdownMetrics, errM := metrics.InitMetricsProvider(ctx, serviceName)
	if errM != nil {
		return nil, fmt.Errorf("init metrics: %w", errM)
	}
	a, err := app.Bootstrap(
		app.WithConfig(),
		app.WithLogger(lgr),
		app.WithLoggerShutdown(shutdownLogger),
		app.WithTracerShutdown(shutdownTracer),
		app.WithMetricsShutdown(shutdownMetrics),
	)
	if err != nil {
		return nil, fmt.Errorf("bootstrap: %w", err)
	}
	return a, nil
}
