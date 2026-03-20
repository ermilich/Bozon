package memory

import (
	"Bozon/internal/comments/dal"
	"Bozon/internal/comments/domain"
	"Bozon/internal/pkg/db"
	"context"
	"sort"
	"sync"
)

type commentRepository struct {
	mu       sync.RWMutex
	comments map[int64]domain.Comment
	lastID   int64
}

func NewCommentRepository() dal.CommentRepository {
	return &commentRepository{
		comments: make(map[int64]domain.Comment),
	}
}

func (m *commentRepository) CreateComment(ctx context.Context, q db.Querier, comm *domain.Comment) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.lastID++
	comm.ID = m.lastID
	m.comments[comm.ID] = *comm
	return nil
}

func (m *commentRepository) GetCommentById(ctx context.Context, q db.Querier, id int64) (domain.Comment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	comment, ok := m.comments[id]
	if !ok {
		return domain.EmptyComment, nil
	}
	return comment, nil
}

func (m *commentRepository) collectReplies(result *[]domain.Comment, parentID int64, depth, maxDepth int) {
	if depth >= maxDepth {
		return
	}

	children := m.childrenOf(parentID, 0, 3)
	for _, child := range children {
		*result = append(*result, child)
		m.collectReplies(result, child.ID, depth+1, maxDepth)
	}
}

func (m *commentRepository) childrenOf(parentID, afterID int64, limit int) []domain.Comment {
	var children []domain.Comment
	for _, c := range m.comments {
		if c.ParentID != nil && *c.ParentID == parentID && c.ID > afterID {
			children = append(children, c)
		}
	}
	sort.Slice(children, func(i, j int) bool {
		return children[i].CreatedAt.Before(children[j].CreatedAt)
	})
	if len(children) > limit {
		children = children[:limit]
	}
	return children
}

func (m *commentRepository) GetTopCommentsAndRepliesByPostId(ctx context.Context, q db.Querier, postID int64) ([]domain.Comment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var roots []domain.Comment
	for _, c := range m.comments {
		if c.PostID == postID && c.ParentID == nil {
			roots = append(roots, c)
		}
	}
	sort.Slice(roots, func(i, j int) bool {
		return roots[i].CreatedAt.Before(roots[j].CreatedAt)
	})
	if len(roots) > 3 {
		roots = roots[:3]
	}

	if len(roots) == 0 {
		return nil, nil
	}

	var result []domain.Comment
	for _, root := range roots {
		result = append(result, root)
		m.collectReplies(&result, root.ID, 0, 2)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result, nil
}

func (m *commentRepository) GetNextRootCommentsByPostId(ctx context.Context, q db.Querier, afterID, postID int64) ([]domain.Comment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var roots []domain.Comment
	for _, c := range m.comments {
		if c.ParentID == nil && c.ID > afterID && c.PostID == postID {
			roots = append(roots, c)
		}
	}
	sort.Slice(roots, func(i, j int) bool {
		return roots[i].CreatedAt.Before(roots[j].CreatedAt)
	})
	if len(roots) > 3 {
		roots = roots[:3]
	}

	if len(roots) == 0 {
		return nil, nil
	}

	var result []domain.Comment
	for _, root := range roots {
		result = append(result, root)
		m.collectReplies(&result, root.ID, 0, 2)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result, nil
}

func (m *commentRepository) GetRepliesByParentId(ctx context.Context, q db.Querier, parentID, afterID int64) ([]domain.Comment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	roots := m.childrenOf(parentID, afterID, 3)
	if len(roots) == 0 {
		return nil, nil
	}

	var result []domain.Comment
	for _, root := range roots {
		result = append(result, root)
		m.collectReplies(&result, root.ID, 0, 2)
	}

	return result, nil
}
