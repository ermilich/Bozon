package commands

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

func TestCreatePostHandler(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	req := CreatePostRequest{
		AuthorID:        1,
		Content:         "Test bozon post",
		ResponseAllowed: true,
	}

	t.Run("Success_CreatePost", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockPostRepo := mocks.NewMockPostRepository(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("CreatePost", ctx, mock.Anything, mock.AnythingOfType("*domain.Post")).
			Return(nil).
			Run(func(args mock.Arguments) {
				p := args.Get(2).(*domain.Post)
				p.ID = 671
			})

		res, err := CreatePostHandler(ctx, mockDB, req, logger)

		assert.NoError(t, err)
		assert.Equal(t, int64(671), res.ID)
		assert.Equal(t, req.AuthorID, res.AuthorId)
		assert.Equal(t, req.Content, res.Content)
		assert.Equal(t, req.ResponseAllowed, res.ResponseAllowed)

		mockPostRepo.AssertExpectations(t)
	})

	t.Run("Failure_DatabaseError", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockPostRepo := mocks.NewMockPostRepository(t)

		dbErr := errors.New("persistence error")

		mockDB.On("DB").Return(nil)
		mockDB.On("Posts").Return(mockPostRepo)

		mockPostRepo.On("CreatePost", ctx, mock.Anything, mock.AnythingOfType("*domain.Post")).
			Return(dbErr)

		res, err := CreatePostHandler(ctx, mockDB, req, logger)

		assert.Error(t, err)
		assert.Equal(t, err, dbErr)
		assert.Equal(t, domain.EmptyPost, res)

		mockPostRepo.AssertExpectations(t)
	})
}
