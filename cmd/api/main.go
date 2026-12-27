package main

import (
	"PostsApp/internal/application/post"
	"PostsApp/internal/config"
	httpPost "PostsApp/internal/delivery/http/post"
	"PostsApp/internal/infrastructure/persistence/postgres"
	"net/http"
)

func main() {
	cfg := config.Load()
	db, err := postgres.NewConnection(&cfg)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	postRepository := postgres.NewPostRepository(db)

	getPostUseCase := post.NewGetPostUseCase(postRepository)

	postHandler := httpPost.NewHandler(
		getPostUseCase,
	)

	mux := http.NewServeMux()
	httpPost.RegisterRoutes(mux, postHandler)

	server := http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}
	for err := server.ListenAndServe(); err != nil; {
		return
	}
}
