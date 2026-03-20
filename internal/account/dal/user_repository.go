package dal

import (
	"Bozon/internal/account/domain"
	"Bozon/internal/pkg/db"
	"context"
)

//go:generate mockery
type UserRepository interface {
	CreateUser(ctx context.Context, db db.Querier, user *domain.User) error
	GetUserByEmail(ctx context.Context, q db.Querier, email string) (domain.User, error)
	IsUserExistsByEmailOrUsername(ctx context.Context, q db.Querier, email, username string) (bool, error)
	GetUserById(ctx context.Context, q db.Querier, id int64) (domain.User, error)
}
