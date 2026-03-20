package dal

import (
	"Bozon/internal/comments/dal"
	"Bozon/internal/comments/domain"
	"Bozon/internal/pkg/db"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"go.uber.org/zap"
)

type commentRepository struct {
	builder squirrel.StatementBuilderType
	logger  *zap.Logger
}

func NewCommentRepository(logger *zap.Logger) dal.CommentRepository {
	return &commentRepository{
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
		logger:  logger,
	}
}

func (c *commentRepository) CreateComment(ctx context.Context, q db.Querier, comm *domain.Comment) error {
	query, args, err := c.builder.
		Insert("comments").
		Columns("post_id", "parent_id", "author_id", "content", "created_at", "updated_at").
		Values(comm.PostID, comm.ParentID, comm.AuthorID, comm.Content, comm.CreatedAt, comm.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()

	if err != nil {
		c.logger.Error("failed to create query for CreateComment", zap.Error(err))
		return fmt.Errorf("build query %w", err)
	}

	if err = q.QueryRowxContext(ctx, query, args...).Scan(&comm.ID); err != nil {
		c.logger.Error("failed to create query for CreateComment", zap.Error(err))
		return fmt.Errorf("exec query %w", err)
	}

	return nil
}

func (c *commentRepository) GetTopCommentsAndRepliesByPostId(ctx context.Context, q db.Querier, id int64) ([]domain.Comment, error) {
	const query = `
WITH RECURSIVE cte_comments AS ((SELECT *, 0 AS depth
                                 FROM comments
                                 WHERE parent_id IS NULL AND post_id = $1
                                 ORDER BY created_at ASC
                                 LIMIT 3)

                                UNION ALL

                                SELECT c.*, cte.depth + 1
                                FROM cte_comments cte
                                         CROSS JOIN LATERAL (
                                    SELECT *
                                    FROM comments
                                    WHERE parent_id = cte.id
                                    ORDER BY created_at ASC
                                    LIMIT 3
                                    ) c
                                WHERE cte.depth < 2)
SELECT *
FROM cte_comments
ORDER BY created_at ASC`

	var result []dal.CommentWithDepth
	if err := q.SelectContext(ctx, &result, query, id); err != nil {
		c.logger.Error("failed to get comments by id", zap.Error(err))
		return nil, err
	}

	if len(result) == 0 {
		return nil, nil
	}

	comments := make([]domain.Comment, len(result), len(result))
	for i, comment := range result {
		comments[i] = comment.Comment
	}

	return comments, nil
}

func (c *commentRepository) GetNextRootCommentsByPostId(ctx context.Context, q db.Querier, commentAfterId, postId int64) ([]domain.Comment, error) {
	const query = `WITH RECURSIVE cte_comments AS (
    (SELECT *, 0 AS depth
     FROM comments
     WHERE parent_id IS NULL
       AND id > $1 AND post_id = $2
     ORDER BY created_at ASC
     LIMIT 3)

    UNION ALL

    SELECT c.*, cte.depth + 1
    FROM cte_comments cte
             CROSS JOIN LATERAL (
        SELECT *
        FROM comments
        WHERE parent_id = cte.id
        ORDER BY created_at ASC
        LIMIT 3
        ) c
    WHERE cte.depth < 2
)
SELECT *
FROM cte_comments
ORDER BY created_at ASC;`

	var result []dal.CommentWithDepth
	if err := q.SelectContext(ctx, &result, query, commentAfterId, postId); err != nil {
		c.logger.Error("failed to get comments by id", zap.Error(err))
		return nil, err
	}

	if len(result) == 0 {
		return nil, nil
	}

	comments := make([]domain.Comment, len(result), len(result))
	for i, comment := range result {
		comments[i] = comment.Comment
	}

	return comments, nil
}

func (c *commentRepository) GetRepliesByParentId(ctx context.Context, q db.Querier, parentId, afterId int64) ([]domain.Comment, error) {
	const query = `WITH RECURSIVE cte_comments AS (
    (SELECT *, 0 AS depth
     FROM comments
     WHERE parent_id = $1
       AND id > $2
     ORDER BY created_at ASC
     LIMIT 3)

    UNION ALL

    SELECT c.*, cte.depth + 1
    FROM cte_comments cte
             CROSS JOIN LATERAL (
        SELECT *
        FROM comments
        WHERE parent_id = cte.id
        ORDER BY created_at ASC
        LIMIT 3
        ) c
    WHERE cte.depth < 2
)
SELECT *
FROM cte_comments;`

	var result []dal.CommentWithDepth
	if err := q.SelectContext(ctx, &result, query, parentId, afterId); err != nil {
		c.logger.Error("failed to get comments by id", zap.Error(err))
		return nil, err
	}

	if len(result) == 0 {
		return nil, nil
	}

	comments := make([]domain.Comment, len(result), len(result))
	for i, comment := range result {
		comments[i] = comment.Comment
	}

	return comments, nil
}

func (c *commentRepository) GetCommentById(ctx context.Context, q db.Querier, id int64) (domain.Comment, error) {
	query, args, err := c.builder.
		Select("*").
		From("comments").
		Where(squirrel.Eq{"id": id}).
		Limit(1).
		ToSql()

	if err != nil {
		c.logger.Error("failed to get comment by id", zap.Error(err))
		return domain.EmptyComment, err
	}

	var comment domain.Comment
	if err = q.GetContext(ctx, &comment, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.EmptyComment, nil
		}
		c.logger.Error("failed to create query for GetCommentById", zap.Error(err))
		return domain.EmptyComment, err
	}

	return comment, nil
}
