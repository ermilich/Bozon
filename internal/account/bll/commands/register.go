package commands

import (
	"Bozon/internal/account/bll"
	"Bozon/internal/account/domain"
	"Bozon/internal/infrastructure/db"
	"context"
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"go.uber.org/zap"
)

type RegisterUserRequest struct {
	Username string
	Password string
	Email    string
}

func (r *RegisterUserRequest) Validate() error {
	return validation.ValidateStruct(r,
		validation.Field(&r.Username, validation.Required, validation.RuneLength(3, 32)),
		validation.Field(&r.Email, validation.Required, is.Email),
		validation.Field(&r.Password, bll.PasswordRules...))
}

func RegisterUserHandler(ctx context.Context, dbContext db.DBContext, req RegisterUserRequest, logger *zap.Logger) (domain.User, error) {
	user, err := domain.NewUser(req.Username, req.Password, req.Email)
	if err != nil {
		logger.Error("failed to create domain user object")
		return domain.EmptyUser, err
	}

	tx, rollback, err := dbContext.BeginTransaction(ctx, nil)
	if err != nil {
		logger.Error("failed to begin transaction")
		return domain.EmptyUser, err
	}
	defer rollback()

	isExist, err := dbContext.Users().IsUserExistsByEmailOrUsername(ctx, tx, req.Email, req.Username)
	if err != nil {
		logger.Error("error checking existing user by email", zap.Error(err))
		return domain.EmptyUser, err
	}

	if isExist {
		return domain.EmptyUser, fmt.Errorf("user with current email or username already exists")
	}

	if err = dbContext.Users().CreateUser(ctx, tx, &user); err != nil {
		logger.Error("error creating user", zap.Error(err))
		return domain.EmptyUser, err
	}

	if err = tx.Commit(); err != nil {
		logger.Error("failed to commit transaction", zap.Error(err))
		return domain.EmptyUser, err
	}

	return user, nil
}
