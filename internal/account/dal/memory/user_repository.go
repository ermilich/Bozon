package memory

import (
	"Bozon/internal/account/dal"
	"Bozon/internal/account/domain"
	"Bozon/internal/pkg/db"
	"context"
	"sync"
)

type userRepository struct {
	mu     sync.RWMutex
	users  map[int64]domain.User
	lastID int64
}

func NewUserRepository() dal.UserRepository {
	return &userRepository{
		users: make(map[int64]domain.User),
	}
}

func (m *userRepository) CreateUser(ctx context.Context, q db.Querier, user *domain.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.lastID++
	user.ID = m.lastID

	m.users[user.ID] = *user
	return nil
}

func (m *userRepository) GetUserByEmail(ctx context.Context, q db.Querier, email string) (domain.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return domain.EmptyUser, nil
}

func (m *userRepository) GetUserById(ctx context.Context, q db.Querier, id int64) (domain.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	user, ok := m.users[id]
	if !ok {
		return domain.EmptyUser, nil
	}
	return user, nil
}

func (m *userRepository) IsUserExistsByEmailOrUsername(ctx context.Context, q db.Querier, email, username string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, user := range m.users {
		if user.Email == email || user.Username == username {
			return true, nil
		}
	}

	return false, nil
}
