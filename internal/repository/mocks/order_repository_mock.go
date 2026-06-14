package mocks

import (
	"context"

	"github.com/benderrr/digimart/internal/domain"
)

type MockOrderRepository struct {
	CreateFn              func(ctx context.Context, order *domain.Order) error
	GetByIDFn             func(ctx context.Context, id int64) (*domain.Order, error)
	GetByIdempotencyKeyFn func(ctx context.Context, key string) (*domain.Order, error)
	ListByUserIDFn        func(ctx context.Context, userID int64, limit, offset int) ([]*domain.Order, error)
	UpdateStatusFn        func(ctx context.Context, id int64, status domain.OrderStatus) error
}

func (m *MockOrderRepository) Create(ctx context.Context, order *domain.Order) error {
	if m.CreateFn != nil {
		return m.CreateFn(ctx, order)
	}
	return nil
}

func (m *MockOrderRepository) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	if m.GetByIDFn != nil {
		return m.GetByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *MockOrderRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Order, error) {
	if m.GetByIdempotencyKeyFn != nil {
		return m.GetByIdempotencyKeyFn(ctx, key)
	}
	return nil, nil
}

func (m *MockOrderRepository) ListByUserID(ctx context.Context, userID int64, limit, offset int) ([]*domain.Order, error) {
	if m.ListByUserIDFn != nil {
		return m.ListByUserIDFn(ctx, userID, limit, offset)
	}
	return nil, nil
}

func (m *MockOrderRepository) UpdateStatus(ctx context.Context, id int64, status domain.OrderStatus) error {
	if m.UpdateStatusFn != nil {
		return m.UpdateStatusFn(ctx, id, status)
	}
	return nil
}
