package queries

import (
	"Bozon/internal/infrastructure/db"
	"Bozon/internal/pkg/http"
	"Bozon/internal/posts/dal"
	"Bozon/internal/posts/domain"
	"context"

	"go.uber.org/zap"
)

type GetPostsByTimeWithPaginationRequest struct {
	http.Pagination
}

type GetPostsByTimeWithPaginationResponse struct {
	Posts      []domain.Post
	TotalCount int64
}

func GetPostsByTimeWithPaginationHandler(
	ctx context.Context,
	dbContext db.DBContext,
	req GetPostsByTimeWithPaginationRequest,
	logger *zap.Logger,
) (GetPostsByTimeWithPaginationResponse, error) {

	params := dal.GetPostsListParams{
		Limit:  uint64(req.Limit),
		Offset: uint64((req.Page - 1) * req.Limit),
	}

	posts, totalCount, err := dbContext.Posts().GetPostsByTimeWithPagination(ctx, dbContext.DB(), params)
	if err != nil {
		logger.Error("failed to get posts by time with pagination", zap.Error(err))
		return GetPostsByTimeWithPaginationResponse{}, err
	}

	return GetPostsByTimeWithPaginationResponse{
		Posts:      posts,
		TotalCount: totalCount,
	}, nil

}
