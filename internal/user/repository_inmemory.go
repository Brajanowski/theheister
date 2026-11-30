package user

import "sync"

type InMemoryUserRepository struct {
	mu 		sync.Mutex
	users 	map[string]User
}

func NewInMemoryRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users: make(map[string]User),
	}
}

func (r *InMemoryUserRepository) Save(id string, user User) {
	r.users[id] = user
}

func (r *InMemoryUserRepository) GetByID(id string) User {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, _ := r.users[id]
	return user
}

