package queries

import (
	"Bozon/internal/comments/domain"
	"Bozon/internal/infrastructure/db"
	"context"

	"go.uber.org/zap"
)

func GetRepliesByParentIdHandler(ctx context.Context, dbContext db.DBContext, parentId, afterId int64, logger *zap.Logger) ([]domain.Comment, error) {
	comments, err := dbContext.Comment().GetRepliesByParentId(ctx, dbContext.DB(), parentId, afterId)
	if err != nil {
		logger.Error("failed to get next replies comments", zap.Error(err))
		return nil, err
	}

	return comments, nil
}
