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

func ptrInt64(v int64) *int64 {
	return &v
}

func TestGetFirstPostCommentsByIdHandler(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	postId := int64(1)

	t.Run("Success_GettingComments", func(t *testing.T) {
		mockCommentRepo := mocks.NewMockCommentRepository(t)
		mockDB := mocks.NewMockDBContext(t)

		expectedComments := []domain.Comment{
			{ID: 1, PostID: postId, Content: "Root Comment One1"},
			{ID: 2, PostID: postId, ParentID: ptrInt64(1), Content: "Reply On Root Comment One1"},
		}

		mockDB.On("DB").Return(nil)
		mockDB.On("Comment").Return(mockCommentRepo)

		mockCommentRepo.On("GetTopCommentsAndRepliesByPostId", ctx, mock.Anything, postId).
			Return(expectedComments, nil)

		res, err := GetTopCommentsByPostIdHandler(ctx, mockDB, postId, logger)

		assert.NoError(t, err)
		assert.Equal(t, expectedComments, res)
		assert.Len(t, res, 2)

		mockCommentRepo.AssertExpectations(t)
	})

	t.Run("Success_EmptyResult", func(t *testing.T) {
		mockCommentRepo := mocks.NewMockCommentRepository(t)
		mockDB := mocks.NewMockDBContext(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Comment").Return(mockCommentRepo)

		mockCommentRepo.On("GetTopCommentsAndRepliesByPostId", ctx, mock.Anything, postId).
			Return(nil, nil)

		res, err := GetTopCommentsByPostIdHandler(ctx, mockDB, postId, logger)

		assert.NoError(t, err)
		assert.Nil(t, res)
		assert.Empty(t, res)

		mockCommentRepo.AssertExpectations(t)
	})

	t.Run("Failure_DatabaseError", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockCommentRepo := mocks.NewMockCommentRepository(t)

		dbErr := errors.New("persistence error")

		mockDB.On("DB").Return(nil)
		mockDB.On("Comment").Return(mockCommentRepo)

		mockCommentRepo.On("GetTopCommentsAndRepliesByPostId", ctx, mock.Anything, postId).
			Return(nil, dbErr)

		res, err := GetTopCommentsByPostIdHandler(ctx, mockDB, postId, logger)

		assert.Error(t, err)
		assert.Equal(t, err, dbErr)
		assert.Nil(t, res)

		mockCommentRepo.AssertExpectations(t)
	})

}
