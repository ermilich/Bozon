package queries

import (
	"Bozon/internal/infrastructure/db"
	"Bozon/internal/posts/domain"
	"context"

	"go.uber.org/zap"
)

func GetPostByIdHandler(ctx context.Context, dbContext db.DBContext, id int64, logger *zap.Logger) (domain.Post, error) {
	post, err := dbContext.Posts().GetPostById(ctx, dbContext.DB(), id)
	if err != nil {
		logger.Error("failed to get post by id", zap.Error(err), zap.Int64("id", id))
		return domain.EmptyPost, err
	}

	return post, nil
}
