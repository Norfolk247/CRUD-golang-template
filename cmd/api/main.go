package main

import (
	"PostsApp/internal/application/post"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"PostsApp/internal/app"
	"PostsApp/internal/config"
	httpPost "PostsApp/internal/delivery/http/post"
	"PostsApp/internal/infrastructure/persistence/postgres"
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

	db, err := postgres.NewConnection(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	postRepository := postgres.NewPostRepository(db)
	getPostUseCase := post.NewGetPostUseCase(postRepository)

	postHandler := httpPost.NewHandler(getPostUseCase)

	mux := http.NewServeMux()
	httpPost.RegisterRoutes(mux, postHandler)

	application := app.New(mux, ":8080")

	return application.Run(ctx)
}
