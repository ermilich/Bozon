package queries

import (
	"Bozon/internal/account/domain"
	"Bozon/internal/infrastructure/db"
	"context"
	"errors"

	"go.uber.org/zap"
)

type LoginRequest struct {
	Email    string
	Password string
}

type LoginResponse struct {
	domain.User
	Token string
}

func LoginUserHandler(ctx context.Context, dbContext db.DBContext, req LoginRequest, logger *zap.Logger) (LoginResponse, error) {
	user, err := dbContext.Users().GetUserByEmail(ctx, dbContext.DB(), req.Email)
	errLogin := errors.New("invalid email or password")
	if err != nil {
		logger.Error("failed to find user by email", zap.String("email", req.Email), zap.Error(err))
		return LoginResponse{}, errLogin
	}

	if user == domain.EmptyUser {
		return LoginResponse{}, errLogin
	}

	if !domain.CheckPasswordHash(req.Password, user.Password) {
		return LoginResponse{}, errLogin
	}

	token, err := domain.GenerateToken(user.ID)
	if err != nil {
		logger.Error("failed to generate token", zap.String("email", req.Email), zap.Error(err))
		return LoginResponse{}, errLogin
	}

	return LoginResponse{
		User:  user,
		Token: token,
	}, nil
}
