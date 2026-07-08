package main

import (
	"context"
	"fmt"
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

	a, err := run()
	if err != nil {
		log.Fatal(err)
	}

	a.Start(ctx)

	if errShutdown := a.Shutdown(); errShutdown != nil {
		log.Printf("shutdown error: %v", errShutdown)
	}
	log.Println("worker stopped")
}

func run() (*app.App, error) {
	a, err := app.Bootstrap(app.WithConfig())
	if err != nil {
		return nil, fmt.Errorf("bootstrap: %w", err)
	}

	return a, nil
}
