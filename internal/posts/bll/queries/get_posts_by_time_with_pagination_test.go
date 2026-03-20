package queries

import (
	"Bozon/internal/posts/dal"
	"Bozon/internal/posts/domain"
	"Bozon/mocks"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestGetPostsByTimeWithPaginationHandler(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	req := GetPostsByTimeWithPaginationRequest{}
	req.Limit = 10
	req.Page = 1

	t.Run("Success_GettingFirstPage", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockPostRepo := mocks.NewMockPostRepository(t)

		expectedPosts := []domain.Post{
			{ID: 1, Content: "Post 1"},
			{ID: 2, Content: "Post 2"},
		}
		var expectedTotal int64 = 25

		expectedParams := dal.GetPostsListParams{
			Limit:  10,
			Offset: 0,
		}

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostsByTimeWithPagination", ctx, mock.Anything, expectedParams).
			Return(expectedPosts, expectedTotal, nil)

		res, err := GetPostsByTimeWithPaginationHandler(ctx, mockDB, req, logger)

		assert.NoError(t, err)
		assert.Equal(t, expectedTotal, res.TotalCount)
		assert.Len(t, res.Posts, 2)
		assert.Equal(t, "Post 1", res.Posts[0].Content)
	})

	t.Run("Success_GettingSecondPage", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockPostRepo := mocks.NewMockPostRepository(t)

		req.Page = 2
		expectedParams := dal.GetPostsListParams{
			Limit:  10,
			Offset: 10,
		}

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostsByTimeWithPagination", ctx, mock.Anything, expectedParams).
			Return([]domain.Post{{ID: 11}}, int64(25), nil)

		res, err := GetPostsByTimeWithPaginationHandler(ctx, mockDB, req, logger)

		assert.NoError(t, err)
		assert.Len(t, res.Posts, 1)
		assert.Equal(t, int64(11), res.Posts[0].ID)
	})

	t.Run("Success_EmptyResult", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockPostRepo := mocks.NewMockPostRepository(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostsByTimeWithPagination", ctx, mock.Anything, mock.Anything).
			Return(nil, int64(0), nil)

		res, err := GetPostsByTimeWithPaginationHandler(ctx, mockDB, req, logger)

		assert.NoError(t, err)
		assert.Equal(t, int64(0), res.TotalCount)
		assert.Nil(t, res.Posts)
	})

	t.Run("Failure_DatabaseError", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockPostRepo := mocks.NewMockPostRepository(t)

		dbErr := errors.New("persistence error")

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostsByTimeWithPagination", ctx, mock.Anything, mock.Anything).
			Return(nil, int64(0), dbErr)

		res, err := GetPostsByTimeWithPaginationHandler(ctx, mockDB, req, logger)

		assert.Error(t, err)
		assert.ErrorIs(t, err, dbErr)
		assert.Equal(t, int64(0), res.TotalCount)
		assert.Empty(t, res.Posts)
	})
}
