package store

import "sync"

//хранит пользователей в обычной map
type InMemoryStore struct {
	mu    sync.RWMutex
	users map[string]User
}

//создание хранилища с тестовыми пользователями
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		users: map[string]User{
			"admin": {Username: "admin", Password: "secret"},
			"alice": {Username: "alice", Password: "password123"},
		},
	}
}

//Get получает пользователя по имени
func (s *InMemoryStore) Get(username string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[username]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return user, nil
}

//сохраняет нового пользователя
func (s *InMemoryStore) Save(user User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.users[user.Username] = user
	return nil
}
