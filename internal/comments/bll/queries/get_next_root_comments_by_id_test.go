package queries

import (
	"Bozon/internal/comments/domain"
	"Bozon/mocks"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestGetNextRootCommentsAndRepliesByIdHandler(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	commentAfterId := int64(5)
	postId := int64(1)

	t.Run("Success_GettingNextRootComments", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockCommentRepo := mocks.NewMockCommentRepository(t)

		expectedComments := []domain.Comment{
			{ID: 6, PostID: postId, Content: "Root Comment 6"},
			{ID: 55, PostID: postId, Content: "Root Comment 55"},
			{ID: 444, PostID: postId, Content: "Root Comment 444"},
		}

		mockDB.On("DB").Return(nil)
		mockDB.On("Comment").Return(mockCommentRepo)

		mockCommentRepo.On("GetNextRootCommentsByPostId", ctx, mock.Anything, commentAfterId, postId).
			Return(expectedComments, nil)

		res, err := GetNextRootCommentsByPostIdHandler(ctx, mockDB, commentAfterId, postId, logger)

		assert.NoError(t, err)
		assert.Equal(t, expectedComments, res)
		assert.Len(t, res, 3)

		mockCommentRepo.AssertExpectations(t)
	})

	t.Run("Success_EmptyResult", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockCommentRepo := mocks.NewMockCommentRepository(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Comment").Return(mockCommentRepo)

		mockCommentRepo.On("GetNextRootCommentsByPostId", ctx, mock.Anything, commentAfterId, postId).
			Return(nil, nil)

		res, err := GetNextRootCommentsByPostIdHandler(ctx, mockDB, commentAfterId, postId, logger)

		assert.NoError(t, err)
		assert.Nil(t, res)
		assert.Empty(t, res)

		mockCommentRepo.AssertExpectations(t)
	})

	t.Run("Failure_DatabaseError", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockCommentRepo := mocks.NewMockCommentRepository(t)

		dbErr := errors.New("database error")

		mockDB.On("DB").Return(nil)
		mockDB.On("Comment").Return(mockCommentRepo)

		mockCommentRepo.On("GetNextRootCommentsByPostId", ctx, mock.Anything, commentAfterId, postId).
			Return(nil, dbErr)

		res, err := GetNextRootCommentsByPostIdHandler(ctx, mockDB, commentAfterId, postId, logger)

		assert.Error(t, err)
		assert.Equal(t, err, dbErr)
		assert.Nil(t, res)

		mockCommentRepo.AssertExpectations(t)
	})
}
