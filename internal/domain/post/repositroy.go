package post

import "context"

type Repository interface {
	GetAllByPage(ctx context.Context, page int, postsPerPage int) ([]Post, error)
	GetById(ctx context.Context, id int64) (*Post, error)
}
