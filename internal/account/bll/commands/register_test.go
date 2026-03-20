package commands

import (
	"Bozon/internal/account/domain"
	"Bozon/mocks"
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestRegisterUserRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     RegisterUserRequest
		wantErr bool
	}{
		{
			name: "Success_ValidRequest",
			req: RegisterUserRequest{
				Username: "user",
				Email:    "test@example.com",
				Password: "Password123!",
			},
			wantErr: false,
		},
		{
			name: "Failure_UsernameTooShort",
			req: RegisterUserRequest{
				Username: "ab",
				Email:    "test@example.com",
				Password: "Password123!",
			},
			wantErr: true,
		},
		{
			name: "Failure_UsernameTooLong",
			req: RegisterUserRequest{
				Username: "012345678901234567890123456789012",
				Email:    "test@example.com",
				Password: "Password123!",
			},
			wantErr: true,
		},
		{
			name: "Failure_InvalidEmail",
			req: RegisterUserRequest{
				Username: "user",
				Email:    "notEmail",
				Password: "Password123!",
			},
			wantErr: true,
		},
		{
			name: "Failure_EmptyEmail",
			req: RegisterUserRequest{
				Username: "user",
				Email:    "",
				Password: "Password123!",
			},
			wantErr: true,
		},
		{
			name: "Failure_PasswordTooShort",
			req: RegisterUserRequest{
				Username: "user",
				Email:    "test@example.com",
				Password: "123",
			},
			wantErr: true,
		},
		{
			name: "Failure_EmptyFields",
			req: RegisterUserRequest{
				Username: "",
				Email:    "",
				Password: "",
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

func TestRegisterUserHandler(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	req := RegisterUserRequest{
		Username: "test",
		Password: "Password123!",
		Email:    "test@example.com",
	}

	setupTxMock := func() (*sqlx.Tx, sqlmock.Sqlmock) {
		db, mockSQL, _ := sqlmock.New()
		dbx := sqlx.NewDb(db, "postgres")
		mockSQL.ExpectBegin()
		tx, _ := dbx.BeginTxx(ctx, nil)
		return tx, mockSQL
	}

	t.Run("Success_Registration", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockUserRepo := mocks.NewMockUserRepository(t)
		tx, sqlMock := setupTxMock()

		sqlMock.ExpectCommit()

		mockDB.On("BeginTransaction", ctx, mock.Anything).Return(tx, func() {}, nil)
		mockDB.On("Users").Return(mockUserRepo)

		mockUserRepo.On("IsUserExistsByEmailOrUsername", ctx, tx, req.Email, req.Username).Return(false, nil)

		mockUserRepo.On("CreateUser", ctx, tx, mock.AnythingOfType("*domain.User")).
			Return(nil).
			Run(func(args mock.Arguments) {
				u := args.Get(2).(*domain.User)
				u.ID = 1
			})

		res, err := RegisterUserHandler(ctx, mockDB, req, logger)

		assert.NoError(t, err)
		assert.Equal(t, int64(1), res.ID)
		assert.NoError(t, sqlMock.ExpectationsWereMet())
	})

	t.Run("Failure_UserAlreadyExistsByEmail", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockUserRepo := mocks.NewMockUserRepository(t)
		tx, _ := setupTxMock()

		mockDB.On("BeginTransaction", ctx, mock.Anything).Return(tx, func() {}, nil)
		mockDB.On("Users").Return(mockUserRepo)

		mockUserRepo.On("IsUserExistsByEmailOrUsername", ctx, tx, req.Email, req.Username).Return(true, nil)

		res, err := RegisterUserHandler(ctx, mockDB, req, logger)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
		assert.Equal(t, domain.EmptyUser, res)
	})

	t.Run("Failure_DatabaseError", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockUserRepo := mocks.NewMockUserRepository(t)
		tx, _ := setupTxMock()
		dbErr := errors.New("persistence error")

		mockDB.On("BeginTransaction", ctx, mock.Anything).Return(tx, func() {}, nil)
		mockDB.On("Users").Return(mockUserRepo)

		mockUserRepo.On("IsUserExistsByEmailOrUsername", ctx, tx, req.Email, req.Username).Return(false, dbErr)

		res, err := RegisterUserHandler(ctx, mockDB, req, logger)

		assert.Error(t, err)
		assert.Equal(t, err, dbErr)
		assert.Equal(t, domain.EmptyUser, res)
	})

	t.Run("Failure_CommitError", func(t *testing.T) {
		mockDB := mocks.NewMockDBContext(t)
		mockUserRepo := mocks.NewMockUserRepository(t)
		tx, sqlMock := setupTxMock()
		commitErr := errors.New("commit failed")

		sqlMock.ExpectCommit().WillReturnError(commitErr)

		mockDB.On("BeginTransaction", ctx, mock.Anything).Return(tx, func() {}, nil)
		mockDB.On("Users").Return(mockUserRepo)

		mockUserRepo.On("IsUserExistsByEmailOrUsername", ctx, tx, req.Email, req.Username).Return(false, nil)
		mockUserRepo.On("CreateUser", ctx, tx, mock.Anything).Return(nil)

		res, err := RegisterUserHandler(ctx, mockDB, req, logger)

		assert.ErrorIs(t, err, commitErr)
		assert.Equal(t, domain.EmptyUser, res)
	})
}
