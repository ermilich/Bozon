package commands

import (
	commentDomain "Bozon/internal/comments/domain"
	"Bozon/internal/posts/domain"
	"Bozon/mocks"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func ptrInt64(v int64) *int64 {
	return &v
}

func TestCreateCommentRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     CreateCommentRequest
		wantErr bool
	}{
		{
			name: "Success_ValidContent",
			req: CreateCommentRequest{
				Content: "Comment template",
			},
			wantErr: false,
		},
		{
			name: "Failure_EmptyContent",
			req: CreateCommentRequest{
				Content: "",
			},
			wantErr: true,
		},
		{
			name: "Failure_LongContent",
			req: CreateCommentRequest{
				Content: string(make([]rune, 2001)),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCreateCommentHandler(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	postId := int64(1)
	authorId := int64(20)
	parentId := int64(333)

	rootReq := CreateCommentRequest{
		PostID:   postId,
		ParentID: nil,
		AuthorID: authorId,
		Content:  "Root comment template",
	}

	replyReq := CreateCommentRequest{
		PostID:   postId,
		ParentID: ptrInt64(parentId),
		AuthorID: authorId,
		Content:  "Reply comment template",
	}

	t.Run("Success_ValidComment", func(t *testing.T) {
		mockCommentRepo := mocks.NewMockCommentRepository(t)
		mockPostRepo := mocks.NewMockPostRepository(t)
		mockDB := mocks.NewMockDBContext(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Comment").Return(mockCommentRepo)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostById", ctx, mock.Anything, postId).
			Return(domain.Post{ID: postId, ResponseAllowed: true}, nil)

		mockCommentRepo.On("CreateComment", ctx, mock.Anything, mock.MatchedBy(
			func(c *commentDomain.Comment) bool {
				return c.PostID == rootReq.PostID &&
					c.AuthorID == rootReq.AuthorID &&
					c.ParentID == rootReq.ParentID &&
					c.Content == rootReq.Content
			})).Return(nil)

		res, err := CreateCommentHandler(ctx, mockDB, rootReq, logger)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Nil(t, res.ParentID)
		assert.Equal(t, rootReq.Content, res.Content)
		assert.Equal(t, rootReq.AuthorID, res.AuthorID)
		assert.Equal(t, rootReq.ParentID, res.ParentID)
		assert.NotZero(t, res.CreatedAt)
		assert.NotZero(t, res.UpdatedAt)

		mockCommentRepo.AssertExpectations(t)
		mockPostRepo.AssertExpectations(t)
	})

	t.Run("Failure_ResponseNotAllowed", func(t *testing.T) {
		mockPostRepo := mocks.NewMockPostRepository(t)
		mockDB := mocks.NewMockDBContext(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostById", ctx, mock.Anything, postId).
			Return(domain.Post{ID: postId, ResponseAllowed: false}, nil)

		res, err := CreateCommentHandler(ctx, mockDB, rootReq, logger)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "comments for this post not allowed")
		assert.Equal(t, commentDomain.EmptyComment, res)

		mockPostRepo.AssertExpectations(t)
	})

	t.Run("Success_ValidReplyComment", func(t *testing.T) {
		mockCommentRepo := mocks.NewMockCommentRepository(t)
		mockPostRepo := mocks.NewMockPostRepository(t)
		mockDB := mocks.NewMockDBContext(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Comment").Return(mockCommentRepo)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostById", ctx, mock.Anything, postId).
			Return(domain.Post{ID: postId, ResponseAllowed: true}, nil)

		mockCommentRepo.On("GetCommentById", ctx, mock.Anything, parentId).
			Return(commentDomain.Comment{ID: parentId, PostID: postId}, nil)

		mockCommentRepo.On("CreateComment", ctx, mock.Anything, mock.MatchedBy(
			func(c *commentDomain.Comment) bool {
				return c.PostID == replyReq.PostID &&
					c.AuthorID == replyReq.AuthorID &&
					c.Content == replyReq.Content &&
					c.ParentID != nil &&
					*c.ParentID == *replyReq.ParentID
			})).Return(nil)

		res, err := CreateCommentHandler(ctx, mockDB, replyReq, logger)

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.NotNil(t, res.ParentID)
		assert.Equal(t, parentId, *res.ParentID)
		assert.Equal(t, replyReq.Content, res.Content)
		assert.Equal(t, replyReq.AuthorID, res.AuthorID)
		assert.NotZero(t, res.CreatedAt)
		assert.NotZero(t, res.UpdatedAt)

		mockCommentRepo.AssertExpectations(t)
		mockPostRepo.AssertExpectations(t)
	})

	t.Run("Failure_ParentInDifferentPost", func(t *testing.T) {
		mockCommentRepo := mocks.NewMockCommentRepository(t)
		mockPostRepo := mocks.NewMockPostRepository(t)
		mockDB := mocks.NewMockDBContext(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Comment").Return(mockCommentRepo)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostById", ctx, mock.Anything, postId).
			Return(domain.Post{ID: postId, ResponseAllowed: true}, nil)

		mockCommentRepo.On("GetCommentById", ctx, mock.Anything, parentId).
			Return(commentDomain.Comment{ID: parentId, PostID: 671}, nil)

		res, err := CreateCommentHandler(ctx, mockDB, replyReq, logger)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to create comment to comment on different post")
		assert.Equal(t, commentDomain.EmptyComment, res)

		mockCommentRepo.AssertExpectations(t)
		mockPostRepo.AssertExpectations(t)
	})

	t.Run("Failure_PostNotFound", func(t *testing.T) {
		mockPostRepo := mocks.NewMockPostRepository(t)
		mockDB := mocks.NewMockDBContext(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostById", ctx, mock.Anything, postId).
			Return(domain.EmptyPost, errors.New("post not found"))

		res, err := CreateCommentHandler(ctx, mockDB, rootReq, logger)

		assert.Error(t, err)
		assert.Equal(t, commentDomain.EmptyComment, res)

		mockPostRepo.AssertExpectations(t)
	})

	t.Run("Failure_DatabaseError", func(t *testing.T) {
		mockPostRepo := mocks.NewMockPostRepository(t)
		mockDB := mocks.NewMockDBContext(t)

		dbErr := errors.New("persistence error")

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostById", ctx, mock.Anything, postId).
			Return(domain.EmptyPost, dbErr)

		res, err := CreateCommentHandler(ctx, mockDB, rootReq, logger)

		assert.Error(t, err)
		assert.Equal(t, dbErr, err)
		assert.Equal(t, commentDomain.EmptyComment, res)

		mockPostRepo.AssertExpectations(t)
	})
}
