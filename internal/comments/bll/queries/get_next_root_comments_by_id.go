package queries

import (
	"Bozon/internal/comments/domain"
	"Bozon/internal/infrastructure/db"
	"context"
	"fmt"

	"go.uber.org/zap"
)

func GetNextRootCommentsByPostIdHandler(ctx context.Context, dbContext db.DBContext, commentAfterId, postId int64, logger *zap.Logger) ([]domain.Comment, error) {
	comments, err := dbContext.Comment().GetNextRootCommentsByPostId(ctx, dbContext.DB(), commentAfterId, postId)
	if err != nil {
		logger.Error("failed to get next root comments", zap.Error(err))
		return nil, err
	}

	if comments == nil {
		return nil, fmt.Errorf("comments for post %d not found", postId)
	}

	return comments, nil
}
