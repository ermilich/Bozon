package queries

import (
	"Bozon/internal/account/domain"
	"Bozon/mocks"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestLoginUserHandler(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()
	t.Setenv("JWT_SECRET", "test-secret-key")
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/test")
	t.Setenv("STORE_TYPE", "memory")
	email := "test@example.com"
	password := "Password123!"
	hashedPassword, _ := domain.HashPassword(password)

	req := LoginRequest{
		Email:    email,
		Password: password,
	}

	t.Run("Success_Login", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockUserRepo := mocks.NewMockUserRepository(t)

		existingUser := domain.User{
			ID:       1,
			Email:    email,
			Password: hashedPassword,
		}

		mockDB.On("DB").Return(nil)
		mockDB.On("Users").Return(mockUserRepo)

		mockUserRepo.On("GetUserByEmail", ctx, mock.Anything, email).
			Return(existingUser, nil)

		res, err := LoginUserHandler(ctx, mockDB, req, logger)

		assert.NoError(t, err)
		assert.Equal(t, existingUser.ID, res.User.ID)
		assert.Equal(t, existingUser.Email, res.User.Email)
		assert.NotEmpty(t, res.Token)
	})

	t.Run("Failure_UserNotFound", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockUserRepo := mocks.NewMockUserRepository(t)

		mockDB.On("DB").Return(nil)
		mockDB.On("Users").Return(mockUserRepo)

		mockUserRepo.On("GetUserByEmail", ctx, mock.Anything, email).
			Return(domain.EmptyUser, nil)

		res, err := LoginUserHandler(ctx, mockDB, req, logger)

		assert.Error(t, err)
		assert.Equal(t, "invalid email or password", err.Error())
		assert.Empty(t, res.Token)
	})

	t.Run("Failure_WrongPassword", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockUserRepo := mocks.NewMockUserRepository(t)

		existingUser := domain.User{
			ID:       1,
			Email:    email,
			Password: hashedPassword,
		}

		mockDB.On("DB").Return(nil)
		mockDB.On("Users").Return(mockUserRepo)

		mockUserRepo.On("GetUserByEmail", ctx, mock.Anything, email).
			Return(existingUser, nil)

		wrongReq := LoginRequest{
			Email:    email,
			Password: "WrongPassword",
		}

		res, err := LoginUserHandler(ctx, mockDB, wrongReq, logger)

		assert.Error(t, err)
		assert.Equal(t, "invalid email or password", err.Error())
		assert.Empty(t, res.Token)
	})

	t.Run("Failure_DatabaseError", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockUserRepo := mocks.NewMockUserRepository(t)

		dbErr := errors.New("persistence error")

		mockDB.On("DB").Return(nil)
		mockDB.On("Users").Return(mockUserRepo)

		mockUserRepo.On("GetUserByEmail", ctx, mock.Anything, email).
			Return(domain.EmptyUser, dbErr)

		res, err := LoginUserHandler(ctx, mockDB, req, logger)

		assert.Error(t, err)
		assert.Equal(t, "invalid email or password", err.Error())
		assert.Empty(t, res.Token)
	})
}
