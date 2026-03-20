package queries

import (
	"Bozon/internal/comments/domain"
	"Bozon/internal/infrastructure/db"
	"context"
	"fmt"

	"go.uber.org/zap"
)

func GetTopCommentsByPostIdHandler(ctx context.Context, dbContext db.DBContext, postId int64, logger *zap.Logger) ([]domain.Comment, error) {
	comments, err := dbContext.Comment().GetTopCommentsAndRepliesByPostId(ctx, dbContext.DB(), postId)
	if err != nil {
		logger.Error("failed to get top comments by post id", zap.Error(err))
		return nil, err
	}

	if comments == nil {
		return nil, fmt.Errorf("comments for post %d not found", postId)
	}

	return comments, nil
}
