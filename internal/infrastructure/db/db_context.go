package db

import (
	usersDal "Bozon/internal/account/dal"
	commentsDal "Bozon/internal/comments/dal"
	postsDal "Bozon/internal/posts/dal"
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

//go:generate mockery
type DBContext interface {
	Comment() commentsDal.CommentRepository
	Posts() postsDal.PostRepository
	Users() usersDal.UserRepository
	DB() *sqlx.DB
	BeginTransaction(ctx context.Context, options *sql.TxOptions) (*sqlx.Tx, func(), error)
}

type DbContext struct {
	db       *sqlx.DB
	users    usersDal.UserRepository
	posts    postsDal.PostRepository
	comments commentsDal.CommentRepository
}

func (d *DbContext) DB() *sqlx.DB                           { return d.db }
func (d *DbContext) Comment() commentsDal.CommentRepository { return d.comments }
func (d *DbContext) Posts() postsDal.PostRepository         { return d.posts }
func (d *DbContext) Users() usersDal.UserRepository         { return d.users }
func (d *DbContext) BeginTransaction(ctx context.Context, options *sql.TxOptions) (*sqlx.Tx, func(), error) {
	if d.db == nil {
		return nil, func() {}, nil
	}

	tx, err := d.db.BeginTxx(ctx, options)
	if err != nil {
		return nil, nil, err
	}

	return tx, func() {
		if err = tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			zap.L().Error("failed to rollback transaction", zap.Error(err))
		}
	}, nil
}

func NewContext(
	db *sqlx.DB,
	users usersDal.UserRepository,
	posts postsDal.PostRepository,
	comments commentsDal.CommentRepository,
) *DbContext {
	return &DbContext{
		db:       db,
		users:    users,
		posts:    posts,
		comments: comments,
	}
}
