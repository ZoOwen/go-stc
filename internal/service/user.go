package service

import (
	"context"
	"errors"

	"github.com/zoowen/go-stc/internal/model"
	"github.com/zoowen/go-stc/internal/repository"
)

type UserService interface {
	GetByID(ctx context.Context, id int64) (*model.User, error)
}

type userService struct {
	users repository.UserRepository
}

func NewUserService(users repository.UserRepository) UserService {
	return &userService{users: users}
}

func (s *userService) GetByID(ctx context.Context, id int64) (*model.User, error) {
	user, err := s.users.FindByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrUserNotFound
	}
	return user, err
}
