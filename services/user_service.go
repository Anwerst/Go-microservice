package services

import (
	"errors"
	"sync"

	"go-microservice/models"
)

var (
	ErrNotFound = errors.New("user not found")
)

type UserService struct {
	mu     sync.RWMutex
	nextID int
	users  map[int]models.User
}

func NewUserService() *UserService {
	return &UserService{
		nextID: 1,
		users:  make(map[int]models.User),
	}
}

func (s *UserService) List() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.User, 0, len(s.users))
	for _, u := range s.users {
		out = append(out, u)
	}
	return out
}

func (s *UserService) Get(id int) (models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	if !ok {
		return models.User{}, ErrNotFound
	}
	return u, nil
}

func (s *UserService) Create(u models.User) models.User {
	s.mu.Lock()
	defer s.mu.Unlock()

	u.ID = s.nextID
	s.nextID++
	s.users[u.ID] = u
	return u
}

func (s *UserService) Update(id int, u models.User) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.users[id]
	if !ok {
		return models.User{}, ErrNotFound
	}
	u.ID = id
	s.users[id] = u
	return u, nil
}

func (s *UserService) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.users[id]
	if !ok {
		return ErrNotFound
	}
	delete(s.users, id)
	return nil
}
