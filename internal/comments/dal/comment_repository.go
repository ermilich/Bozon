package dal

import (
	"Bozon/internal/comments/domain"
	"Bozon/internal/pkg/db"
	"context"
)

//go:generate mockery
type CommentRepository interface {
	CreateComment(ctx context.Context, q db.Querier, comm *domain.Comment) error
	GetTopCommentsAndRepliesByPostId(ctx context.Context, q db.Querier, id int64) ([]domain.Comment, error)
	GetNextRootCommentsByPostId(ctx context.Context, q db.Querier, commentAfterId, postId int64) ([]domain.Comment, error)
	GetRepliesByParentId(ctx context.Context, q db.Querier, parentId, afterId int64) ([]domain.Comment, error)
	GetCommentById(ctx context.Context, q db.Querier, id int64) (domain.Comment, error)
}

type GetCommentsListParams struct {
	Limit  uint64
	Offset uint64
	Id     int64
}

type CommentWithDepth struct {
	domain.Comment
	Depth int64 `db:"depth"`
}
