package app

import (
	"PostsApp/internal/application/post"
	"PostsApp/internal/config"
	httpPost "PostsApp/internal/delivery/http/post"
	"PostsApp/internal/infrastructure/persistence/postgres"
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	httpDelivery "PostsApp/internal/delivery/http"
)

type App struct {
	httpServer httpDelivery.Server
	db         *sql.DB
}

func New(cfg config.Config, addr string) (*App, error) {
	db, err := postgres.NewConnection(cfg)
	if err != nil {
		return nil, err
	}

	postRepository := postgres.NewPostRepository(db)
	getPostUseCase := post.NewGetPostUseCase(postRepository)
	postHandler := httpPost.NewHandler(getPostUseCase)

	mux := http.NewServeMux()
	httpPost.RegisterRoutes(mux, postHandler)

	return &App{
		httpServer: httpDelivery.NewServer(mux, addr),
		db:         db,
	}, nil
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

func (a *App) Close() error {
	return a.db.Close()
}
