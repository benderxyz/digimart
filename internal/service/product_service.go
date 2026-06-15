package service

import (
	"context"
	"fmt"

	"github.com/benderrr/digimart/internal/domain"
	"github.com/benderrr/digimart/internal/repository"
)

type ProductService struct {
	repo  repository.ProductRepository
	cache *ProductCache
}

func NewProductService(repo repository.ProductRepository, cache *ProductCache) *ProductService {
	return &ProductService{
		repo:  repo,
		cache: cache,
	}
}

func (s *ProductService) CreateProduct(ctx context.Context, product *domain.Product) error {
	if product.Title == "" {
		return fmt.Errorf("product title is required")
	}
	if product.Price < 0 {
		return fmt.Errorf("product price cannot be negative")
	}
	if product.AuthorID <= 0 {
		return fmt.Errorf("invalid author ID")
	}

	return s.repo.Create(ctx, product)
}

func (s *ProductService) GetProduct(ctx context.Context, id int64) (*domain.Product, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid product ID")
	}

	if s.cache != nil {
		product, err := s.cache.Get(ctx, id)
		if err == nil && product != nil {
			return product, nil
		}
	}

	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if s.cache != nil && product != nil {
		_ = s.cache.Set(ctx, product)
	}

	return product, nil
}

func (s *ProductService) ListProducts(ctx context.Context, filter domain.ProductFilter) ([]*domain.Product, int, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	return s.repo.List(ctx, filter)
}

func (s *ProductService) UpdateProduct(ctx context.Context, product *domain.Product) error {
	if product.ID <= 0 {
		return fmt.Errorf("invalid product ID")
	}
	if product.Title == "" {
		return fmt.Errorf("product title is required")
	}
	if product.Price < 0 {
		return fmt.Errorf("product price cannot be negative")
	}

	err := s.repo.Update(ctx, product)
	if err != nil {
		return err
	}

	if s.cache != nil {
		_ = s.cache.Delete(ctx, product.ID)
	}

	return nil
}

func (s *ProductService) DeleteProduct(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid product ID")
	}

	err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	if s.cache != nil {
		_ = s.cache.Delete(ctx, id)
	}

	return nil
}
