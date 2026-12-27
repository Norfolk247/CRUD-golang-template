package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	httpDelivery "PostsApp/internal/delivery/http"
)

type App struct {
	httpServer httpDelivery.Server
}

func New(handler http.Handler, addr string) *App {
	return &App{
		httpServer: httpDelivery.NewServer(handler, addr),
	}
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		errCh <- a.httpServer.Run()
	}()

	select {
	case err := <-errCh:
		return err

	case <-ctx.Done():

	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("http server shutdown: %w", err)
	}

	if err := <-errCh; err != nil {
		return fmt.Errorf("http server: %w", err)
	}

	return nil
}
