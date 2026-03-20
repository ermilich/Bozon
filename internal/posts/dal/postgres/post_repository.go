package dal

import (
	"Bozon/internal/pkg/db"
	"Bozon/internal/posts/dal"
	"Bozon/internal/posts/domain"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"go.uber.org/zap"
)

type postRepository struct {
	builder squirrel.StatementBuilderType
	logger  *zap.Logger
}

func NewPostRepository(logger *zap.Logger) dal.PostRepository {
	return &postRepository{
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
		logger:  logger,
	}
}

func (p *postRepository) CreatePost(ctx context.Context, q db.Querier, post *domain.Post) error {
	query, args, err := p.builder.
		Insert("posts").
		Columns("author_id", "content", "response_allowed", "created_at", "updated_at").
		Values(post.AuthorId, post.Content, post.ResponseAllowed, post.CreatedAt, post.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()

	if err != nil {
		p.logger.Error("failed to build query for CreatePost", zap.Error(err))
		return fmt.Errorf("build query %w", err)
	}

	if err = q.QueryRowxContext(ctx, query, args...).Scan(&post.ID); err != nil {
		return fmt.Errorf("exec query %w", err)
	}

	return nil
}

func (p *postRepository) GetPostById(ctx context.Context, q db.Querier, id int64) (domain.Post, error) {
	query, args, err := p.builder.
		Select("*").
		From("posts").
		Where(squirrel.Eq{"id": id}).
		Limit(1).
		ToSql()

	if err != nil {
		p.logger.Error("failed to build query for GetPostById", zap.Error(err))
		return domain.Post{}, fmt.Errorf("build query %w", err)
	}

	var post domain.Post
	if err = q.GetContext(ctx, &post, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.EmptyPost, nil
		}
		p.logger.Error("failed to exec GetPostById", zap.Error(err))
		return domain.EmptyPost, fmt.Errorf("exec query %w", err)
	}
	return post, nil
}

func (p *postRepository) GetPostsByTimeWithPagination(ctx context.Context, q db.Querier, params dal.GetPostsListParams) ([]domain.Post, int64, error) {
	countQuery, countArgs, err := p.builder.
		Select("COUNT(*)").
		From("posts").
		ToSql()

	if err != nil {
		p.logger.Error("failed to build count query for GetPostsByTimeWithPagination", zap.Error(err))
		return nil, 0, fmt.Errorf("build count query %w", err)
	}
	var totalCount int64
	if err = q.GetContext(ctx, &totalCount, countQuery, countArgs...); err != nil {
		p.logger.Error("failed to exec GetPostsByTimeWithPagination", zap.Error(err))
		return nil, 0, fmt.Errorf("exec query %w", err)
	}

	if totalCount == 0 {
		return nil, 0, nil
	}

	query, args, err := p.builder.
		Select("*").
		From("posts").
		OrderBy("created_at DESC").
		Limit(params.Limit).
		Offset(params.Offset).
		ToSql()

	if err != nil {
		p.logger.Error("failed to build query for GetPostsByTimeWithPagination", zap.Error(err))
		return nil, 0, fmt.Errorf("build query %w", err)
	}

	var result []domain.Post
	if err = q.SelectContext(ctx, &result, query, args...); err != nil {
		p.logger.Error("failed to exec GetPostsByTimeWithPagination", zap.Error(err))
		return nil, 0, fmt.Errorf("select query %w", err)
	}

	return result, totalCount, nil
}
