package service

import (
	model "GC1P3/Model"
	repository "GC1P3/Repository"
	"context"
	"errors"
	"time"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserServ(repo *repository.UserRepository) UserService {
	return UserService{repo: repo}
}

func (s *UserService) Create(ctx context.Context, u *model.User) error {
	u.Created_at = time.Now()
	u.Updated_at = time.Now()

	return s.repo.Create(ctx, u)
}

// func (s *GameService) Get() ([]model.Game, error) {
// 	return s.repo.Get()
// }

func (s *UserService) GetById(ctx context.Context, id string) (model.User, error) {
	if id == "" {
		return model.User{}, errors.New("user id is empty")
	}
	return s.repo.GetById(ctx, id)
}

func (s *UserService) Update(ctx context.Context, u model.User, id string) error {
	if id == "" {
		return errors.New("user id is empty")
	}
	return s.repo.Update(ctx, u, id)
}

func (s *UserService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("user id is empty")
	}
	return s.repo.Delete(ctx, id)
}
