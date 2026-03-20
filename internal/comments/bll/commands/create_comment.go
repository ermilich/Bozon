package commands

import (
	"Bozon/internal/comments/domain"
	"Bozon/internal/infrastructure/db"
	postDomain "Bozon/internal/posts/domain"
	"context"

	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"go.uber.org/zap"
)

type CreateCommentRequest struct {
	PostID   int64  `json:"post_id"`
	ParentID *int64 `json:"parent_id"`
	AuthorID int64  `json:"author_id"`
	Content  string `json:"content"`
}

func (c *CreateCommentRequest) Validate() error {
	return validation.ValidateStruct(c,
		validation.Field(&c.Content, validation.Required, validation.RuneLength(1, 2000)))
}

func CreateCommentHandler(ctx context.Context, dbContext db.DBContext, req CreateCommentRequest, logger *zap.Logger) (domain.Comment, error) {
	post, err := dbContext.Posts().GetPostById(ctx, dbContext.DB(), req.PostID)
	if err != nil {
		logger.Error("failed to get post by id", zap.Int64("id", req.PostID))
		return domain.EmptyComment, err
	}

	if post == postDomain.EmptyPost {
		return domain.EmptyComment, fmt.Errorf("post not found")
	}

	if !post.ResponseAllowed {
		logger.Warn("response not allowed", zap.Int64("id", req.PostID))
		return domain.EmptyComment, fmt.Errorf("comments for this post not allowed")
	}

	if req.ParentID != nil {
		parentComment, err := dbContext.Comment().GetCommentById(ctx, dbContext.DB(), *req.ParentID)
		if err != nil {
			logger.Error("failed to get parent comment by id", zap.Int64("id", req.PostID))
			return domain.EmptyComment, err
		}

		if parentComment == domain.EmptyComment {
			return domain.EmptyComment, fmt.Errorf("parent comment not found")
		}

		if parentComment.PostID != req.PostID {
			logger.Warn("failed to create comment to comment on different post", zap.Int64("id", req.PostID))
			return domain.EmptyComment, fmt.Errorf("failed to create comment to comment on different post")
		}
	}

	comment := domain.NewComment(req.PostID, req.AuthorID, req.ParentID, req.Content)

	if err = dbContext.Comment().CreateComment(ctx, dbContext.DB(), &comment); err != nil {
		logger.Error("failed to create comment", zap.Error(err))
		return domain.EmptyComment, err
	}

	return comment, nil
}
