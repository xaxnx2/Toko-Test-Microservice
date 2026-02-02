package service

import (
	model "GC1P3/Model"
	repository "GC1P3/Repository"
	"context"
	"errors"
	"time"
)

type Orderservice struct {
	repo *repository.OrdersRepository
}

func NewOrderserv(repo *repository.OrdersRepository) Orderservice {
	return Orderservice{repo: repo}
}

func (s *Orderservice) Create(ctx context.Context, u *model.Orders) error {
	u.Created_at = time.Now()
	u.Updated_at = time.Now()
	u.Fufiled = "NO"
	return s.repo.Create(ctx, u)
}

func (s *Orderservice) GetFufiledOrders(ctx context.Context) ([]model.Orders, error) {
	return s.repo.GetFufiledOrders(ctx)
}

func (s *Orderservice) GetById(ctx context.Context, id string) (model.Orders, error) {
	if id == "" {
		return model.Orders{}, errors.New("Orders id is empty")
	}
	return s.repo.GetById(ctx, id)
}

func (s *Orderservice) Update(ctx context.Context, u model.Orders, id string) error {
	if id == "" {
		return errors.New("Orders id is empty")
	}
	return s.repo.Update(ctx, u, id)
}

func (s *Orderservice) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("Orders id is empty")
	}
	return s.repo.Delete(ctx, id)
}
