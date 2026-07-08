package main

import (
	"context"
	"fmt"
	"gophprofile/internal/server/app"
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
	a, err := buildApp()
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

func buildApp() (*app.App, error) {
	a, err := app.Bootstrap(app.WithConfig())
	if err != nil {
		return nil, fmt.Errorf("bootstrap: %w", err)
	}
	return a, nil
}
