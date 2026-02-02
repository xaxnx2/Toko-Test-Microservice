package service

import (
	model "GC1P3/Model"
	repository "GC1P3/Repository"
	"context"
	"errors"
	"time"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductServ(repo *repository.ProductRepository) ProductService {
	return ProductService{repo: repo}
}

func (s *ProductService) Create(ctx context.Context, u *model.Product) error {
	u.Created_at = time.Now()
	u.Updated_at = time.Now()

	return s.repo.Create(ctx, u)
}

// func (s *GameService) Get() ([]model.Game, error) {
// 	return s.repo.Get()
// }

func (s *ProductService) GetById(ctx context.Context, id string) (model.Product, error) {
	if id == "" {
		return model.Product{}, errors.New("Product id is empty")
	}
	return s.repo.GetById(ctx, id)
}

func (s *ProductService) Update(ctx context.Context, u model.Product, id string) error {
	if id == "" {
		return errors.New("Product id is empty")
	}
	return s.repo.Update(ctx, u, id)
}

func (s *ProductService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("Product id is empty")
	}
	return s.repo.Delete(ctx, id)
}
