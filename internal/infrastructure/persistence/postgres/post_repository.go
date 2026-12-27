package postgres

import (
	"PostsApp/internal/domain/post"
	"context"
	"database/sql"
	"fmt"
)

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{
		db: db,
	}
}

func (r *PostRepository) GetById(ctx context.Context, id int64) (*post.Post, error) {
	query := `
		SELECT 
		    p.content, 
		    p.date_created, 
		    u.name
		FROM posts p
		JOIN users u
			ON p.author_id = u.id
		WHERE p.id = $1
	`

	p := &post.Post{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.Content,
		&p.DateCreated,
		&p.Author,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to query post: %w", err)
	}

	return p, nil
}

func (r *PostRepository) GetAllByPage(ctx context.Context, page int, postsPerPage int) ([]post.Post, error) {
	offset := (page - 1) * postsPerPage

	query := `
		SELECT 
		    p.id,
		    p.content,
		    p.date_created,
		    u.name
		FROM posts p
		JOIN users u
			ON p.author_id = u.id
		ORDER BY p.date_created DESC
		OFFSET $1 LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, query, offset, postsPerPage)

	if err != nil {
		return nil, fmt.Errorf("failed to get posts by page: %w", err)
	}
	defer rows.Close()
	posts := make([]post.Post, 0)

	for rows.Next() {
		var p post.Post
		if err := rows.Scan(&p.ID, &p.Content, &p.DateCreated, &p.Author); err != nil {
			return nil, fmt.Errorf("failed to scan post: %w", err)
		}

		posts = append(posts, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate over posts: %w", err)
	}

	return posts, nil
}
