package post

import (
	"PostsApp/internal/domain/post"
	"context"
)

type GetPostUseCase struct {
	repo post.Repository
}

func NewGetPostUseCase(repo post.Repository) *GetPostUseCase {
	return &GetPostUseCase{
		repo: repo,
	}
}

func (uc *GetPostUseCase) Execute(ctx context.Context, id int64) (*post.Post, error) {
	return uc.repo.GetById(ctx, id)
}
