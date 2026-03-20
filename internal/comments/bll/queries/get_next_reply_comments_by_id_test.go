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

func TestGetNextReplyCommentsAndRepliesByIdHandler(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	parentId := int64(1)
	afterId := int64(3)

	t.Run("Success_GettingNextReplies", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockCommentRepo := mocks.NewMockCommentRepository(t)

		expectedComments := []domain.Comment{
			{ID: 9, PostID: 1, ParentID: &parentId, Content: "Next reply 1"},
			{ID: 88, PostID: 1, ParentID: &parentId, Content: "Next reply 2"},
			{ID: 777, PostID: 1, ParentID: &parentId, Content: "Next reply 3"},
		}

		mockDB.On("DB").Return(nil)
		mockDB.On("Comment").Return(mockCommentRepo)

		mockCommentRepo.On("GetRepliesByParentId", ctx, mock.Anything, parentId, afterId).
			Return(expectedComments, nil)

		res, err := GetRepliesByParentIdHandler(ctx, mockDB, parentId, afterId, logger)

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

		mockCommentRepo.On("GetRepliesByParentId", ctx, mock.Anything, parentId, afterId).
			Return(nil, nil)

		res, err := GetRepliesByParentIdHandler(ctx, mockDB, parentId, afterId, logger)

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

		mockCommentRepo.On("GetRepliesByParentId", ctx, mock.Anything, parentId, afterId).
			Return(nil, dbErr)

		res, err := GetRepliesByParentIdHandler(ctx, mockDB, parentId, afterId, logger)

		assert.Error(t, err)
		assert.Equal(t, err, dbErr)
		assert.Nil(t, res)

		mockCommentRepo.AssertExpectations(t)
	})
}
