package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"PostsApp/internal/app"
	"PostsApp/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := run(ctx); err != nil {
		log.Printf("application error: %v", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg := config.Load()

	application, err := app.New(cfg, ":8080")
	if err != nil {
		return err
	}
	defer func() {
		if err := application.Close(); err != nil {
			log.Printf("failed to close app: %v", err)
		}
	}()

	return application.Run(ctx)
}
