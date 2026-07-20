package main

import (
	"context"
	"fmt"
	"gophprofile/internal/shared/tracer"
	"gophprofile/internal/worker/app"
	"log"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer stop()

	a, err := run(ctx)
	if err != nil {
		log.Fatal(err)
	}

	a.Start(ctx)

	if errShutdown := a.Shutdown(ctx); errShutdown != nil {
		log.Printf("shutdown error: %v", errShutdown)
	}
	log.Println("worker stopped")
}

func run(ctx context.Context) (*app.App, error) {
	shutdownTracer, err := tracer.InitTracerProvider(ctx)
	if err != nil {
		return nil, fmt.Errorf("init tracer: %w", err)
	}
	a, err := app.Bootstrap(app.WithConfig(), app.WithTracerShutdown(shutdownTracer))
	if err != nil {
		return nil, fmt.Errorf("bootstrap: %w", err)
	}

	return a, nil
}
