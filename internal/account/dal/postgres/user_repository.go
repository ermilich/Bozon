package postgres

import (
	"Bozon/internal/account/dal"
	"Bozon/internal/account/domain"
	"Bozon/internal/pkg/db"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	"github.com/Masterminds/squirrel"
	"go.uber.org/zap"
)

type userRepository struct {
	builder squirrel.StatementBuilderType
	logger  *zap.Logger
}

func NewUserRepository(logger *zap.Logger) dal.UserRepository {
	return &userRepository{
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
		logger:  logger,
	}
}

func (u *userRepository) CreateUser(ctx context.Context, q db.Querier, user *domain.User) error {
	query, args, err := u.builder.
		Insert("users").
		Columns("username", "password", "email", "created_at", "updated_at").
		Values(user.Username, user.Password, user.Email, user.CreatedAt, user.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()

	if err != nil {
		u.logger.Error("failed to build query for CreateUser", zap.Error(err))
		return fmt.Errorf("build query %w", err)
	}

	if err = q.QueryRowxContext(ctx, query, args...).Scan(&user.ID); err != nil {
		u.logger.Error("failed to create query for CreateUser", zap.Error(err))
		return fmt.Errorf("exec query %w", err)
	}

	return nil
}

func (u *userRepository) GetUserByEmail(ctx context.Context, q db.Querier, email string) (domain.User, error) {
	query, args, err := u.builder.
		Select("*").
		From("users").
		Where(squirrel.Eq{"email": email}).
		Limit(1).
		ToSql()

	if err != nil {
		u.logger.Error("failed to build query for GetUserByEmail", zap.Error(err))
		return domain.EmptyUser, fmt.Errorf("build query: %w", err)
	}

	var user domain.User
	if err = q.GetContext(ctx, &user, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.EmptyUser, nil
		}
		u.logger.Error("failed to create query for GetUserByEmail", zap.String("email", email), zap.Error(err))
		return domain.EmptyUser, fmt.Errorf("get user: %w", err)
	}

	return user, nil
}

func (u *userRepository) IsUserExistsByEmailOrUsername(ctx context.Context, q db.Querier, email, username string) (bool, error) {
	query, args, err := u.builder.
		Select("1").
		From("users").
		Where(
			squirrel.Or{
				squirrel.Eq{"email": email},
				squirrel.Eq{"username": username},
			}).
		ToSql()

	if err != nil {
		u.logger.Error("failed to build query for IsUserExistsByEmailOrUsername", zap.Error(err))
		return false, fmt.Errorf("build query: %w", err)
	}

	var isExist bool
	if err = q.QueryRowxContext(ctx, query, args...).Scan(&isExist); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		u.logger.Error("failed to create query for IsUserExistsByEmailOrUsername", zap.String("email", email), zap.Error(err))
		return false, fmt.Errorf("get user: %w", err)
	}

	return true, nil
}

func (u *userRepository) GetUserById(ctx context.Context, q db.Querier, id int64) (domain.User, error) {
	query, args, err := u.builder.
		Select("*").
		From("users").
		Where(squirrel.Eq{"id": id}).
		Limit(1).
		ToSql()

	if err != nil {
		u.logger.Error("failed to build query for GetUserById", zap.Error(err))
		return domain.EmptyUser, fmt.Errorf("build query: %w", err)
	}

	var user domain.User
	if err = q.GetContext(ctx, &user, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.EmptyUser, nil
		}
		u.logger.Error("failed to create query for GetUserById", zap.String("id", strconv.FormatInt(id, 10)), zap.Error(err))
		return domain.EmptyUser, fmt.Errorf("get user: %w", err)
	}

	return user, nil
}
