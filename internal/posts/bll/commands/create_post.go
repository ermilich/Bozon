package commands

import (
	"Bozon/internal/infrastructure/db"
	"Bozon/internal/posts/domain"
	"context"

	"go.uber.org/zap"
)

type CreatePostRequest struct {
	AuthorID        int64  `json:"author_id"`
	Content         string `json:"content"`
	ResponseAllowed bool   `json:"response_allowed"`
}

func CreatePostHandler(ctx context.Context, dbContext db.DBContext, req CreatePostRequest, logger *zap.Logger) (domain.Post, error) {
	post := domain.NewPost(req.AuthorID, req.Content, req.ResponseAllowed)

	if err := dbContext.Posts().CreatePost(ctx, dbContext.DB(), &post); err != nil {
		logger.Error("failed to create post", zap.Error(err))
		return domain.EmptyPost, err
	}

	return post, nil
}
