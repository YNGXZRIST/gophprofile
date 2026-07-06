package main

import (
	"context"
	"fmt"
	"gophprofile/internal/server/app"
	"log"
	"os/signal"
	"syscall"
	"time"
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
	err = a.Start()

	if err != nil {
		log.Fatal(err)
	}

	<-ctx.Done()

	log.Println("shutting down application...")
	ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if errShutdown := a.Shutdown(ctxShutdown); errShutdown != nil {
		log.Printf("shutdown error: %v", errShutdown)
	}

	log.Println("application stopped")

}

func run() (*app.App, error) {
	a, err := app.Bootstrap(app.WithConfig())
	if err != nil {
		return nil, fmt.Errorf("bootstrap: %w", err)
	}
	return a, nil
}
