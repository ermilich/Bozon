package memory

import (
	"Bozon/internal/pkg/db"
	"Bozon/internal/posts/dal"
	"Bozon/internal/posts/domain"
	"context"
	"sort"
	"sync"
)

type postRepository struct {
	mu     sync.RWMutex
	posts  map[int64]domain.Post
	lastID int64
}

func NewPostRepository() dal.PostRepository {
	return &postRepository{
		posts: make(map[int64]domain.Post),
	}
}

func (m *postRepository) CreatePost(ctx context.Context, q db.Querier, post *domain.Post) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.lastID++
	post.ID = m.lastID

	m.posts[post.ID] = *post
	return nil
}

func (m *postRepository) GetPostById(ctx context.Context, q db.Querier, id int64) (domain.Post, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	post, ok := m.posts[id]
	if !ok {
		return domain.EmptyPost, nil
	}
	return post, nil
}

func (m *postRepository) GetPostsByTimeWithPagination(ctx context.Context, q db.Querier, params dal.GetPostsListParams) ([]domain.Post, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	all := make([]domain.Post, 0, len(m.posts))
	for _, p := range m.posts {
		all = append(all, p)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})

	total := int64(len(all))
	if total == 0 {
		return nil, 0, nil
	}

	start := int(params.Offset)
	if start >= int(total) {
		return nil, total, nil
	}

	end := start + int(params.Limit)
	if end > int(total) {
		end = int(total)
	}

	return all[start:end], total, nil
}
