package main

import (
	"context"
	"fmt"
	"gophprofile/internal/server/app"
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
	err = a.Start()
	if err != nil {
		log.Fatal(err)
	}
	_ = a
}

func run(ctx context.Context) (*app.App, error) {
	a, err := app.Bootstrap(app.WithConfig())
	if err != nil {
		return nil, fmt.Errorf("bootstrap: %w", err)
	}
	return a, nil
}
