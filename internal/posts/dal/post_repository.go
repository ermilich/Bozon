package dal

import (
	"Bozon/internal/pkg/db"
	"Bozon/internal/posts/domain"
	"context"
)

//go:generate mockery
type PostRepository interface {
	CreatePost(ctx context.Context, q db.Querier, post *domain.Post) error
	GetPostById(ctx context.Context, q db.Querier, id int64) (domain.Post, error)
	GetPostsByTimeWithPagination(ctx context.Context, q db.Querier, params GetPostsListParams) ([]domain.Post, int64, error)
}

type GetPostsListParams struct {
	Limit  uint64
	Offset uint64
}
