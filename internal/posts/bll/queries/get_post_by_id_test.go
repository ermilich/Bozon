package queries

import (
	"Bozon/internal/posts/domain"
	"Bozon/mocks"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestGetPostByIdHandler(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	postId := int64(321)

	t.Run("Success_GettingPost", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockPostRepo := mocks.NewMockPostRepository(t)

		expectedPost := domain.Post{
			ID:              postId,
			AuthorId:        671,
			Content:         "Test bozon post",
			ResponseAllowed: true,
		}

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostById", ctx, mock.Anything, postId).
			Return(expectedPost, nil)

		res, err := GetPostByIdHandler(ctx, mockDB, postId, logger)

		assert.NoError(t, err)
		assert.Equal(t, expectedPost, res)
		assert.Equal(t, postId, res.ID)

		mockPostRepo.AssertExpectations(t)
	})

	t.Run("Success_PostNotFound", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockPostRepo := mocks.NewMockPostRepository(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostById", ctx, mock.Anything, postId).
			Return(domain.EmptyPost, nil)

		res, err := GetPostByIdHandler(ctx, mockDB, postId, logger)

		assert.NoError(t, err)
		assert.Equal(t, domain.EmptyPost, res)

		mockPostRepo.AssertExpectations(t)
	})

	t.Run("Failure_DatabaseError", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockPostRepo := mocks.NewMockPostRepository(t)

		dbErr := errors.New("persistence error")

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("GetPostById", ctx, mock.Anything, postId).
			Return(domain.EmptyPost, dbErr)

		res, err := GetPostByIdHandler(ctx, mockDB, postId, logger)

		assert.Error(t, err)
		assert.Equal(t, err, dbErr)
		assert.Equal(t, domain.EmptyPost, res)

		mockPostRepo.AssertExpectations(t)
	})
}
