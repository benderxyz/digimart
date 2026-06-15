package service

import (
	"context"
	"errors"
	"testing"

	"github.com/benderrr/digimart/internal/domain"
	"github.com/benderrr/digimart/internal/repository/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrderService_CreateOrder(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		orderRepo := &mocks.MockOrderRepository{
			GetByIdempotencyKeyFn: func(ctx context.Context, key string) (*domain.Order, error) {
				return nil, nil // заказ не найден
			},
			CreateFn: func(ctx context.Context, order *domain.Order) error {
				order.ID = 1
				return nil
			},
		}

		productRepo := &mocks.MockProductRepository{
			GetByIDFn: func(ctx context.Context, id int64) (*domain.Product, error) {
				return &domain.Product{
					ID:       1,
					Price:    99.99,
					IsActive: true,
				}, nil
			},
		}

		service := NewOrderService(orderRepo, productRepo)

		order := &domain.Order{
			UserID:         1,
			ProductID:      1,
			IdempotencyKey: "test-key-123",
		}

		result, err := service.CreateOrder(ctx, order)

		require.NoError(t, err)
		assert.Equal(t, int64(1), result.ID)
		assert.Equal(t, 99.99, result.Amount)
		assert.Equal(t, domain.OrderStatusPending, result.Status)
	})

	t.Run("idempotency - order already exists", func(t *testing.T) {
		existingOrder := &domain.Order{
			ID:             999,
			UserID:         1,
			ProductID:      1,
			Amount:         99.99,
			Status:         domain.OrderStatusPending,
			IdempotencyKey: "test-key-123",
		}

		orderRepo := &mocks.MockOrderRepository{
			GetByIdempotencyKeyFn: func(ctx context.Context, key string) (*domain.Order, error) {
				return existingOrder, nil
			},
		}

		productRepo := &mocks.MockProductRepository{}

		service := NewOrderService(orderRepo, productRepo)

		order := &domain.Order{
			UserID:         1,
			ProductID:      1,
			IdempotencyKey: "test-key-123",
		}

		result, err := service.CreateOrder(ctx, order)

		require.NoError(t, err)
		assert.Equal(t, int64(999), result.ID) // вернули существующий заказ
	})

	t.Run("invalid user ID", func(t *testing.T) {
		service := NewOrderService(nil, nil)

		order := &domain.Order{
			UserID:         0,
			ProductID:      1,
			IdempotencyKey: "test-key",
		}

		_, err := service.CreateOrder(ctx, order)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid user ID")
	})

	t.Run("invalid product ID", func(t *testing.T) {
		service := NewOrderService(nil, nil)

		order := &domain.Order{
			UserID:         1,
			ProductID:      0,
			IdempotencyKey: "test-key",
		}

		_, err := service.CreateOrder(ctx, order)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid product ID")
	})

	t.Run("missing idempotency key", func(t *testing.T) {
		service := NewOrderService(nil, nil)

		order := &domain.Order{
			UserID:    1,
			ProductID: 1,
		}

		_, err := service.CreateOrder(ctx, order)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "idempotency key is required")
	})

	t.Run("product not found", func(t *testing.T) {
		orderRepo := &mocks.MockOrderRepository{
			GetByIdempotencyKeyFn: func(ctx context.Context, key string) (*domain.Order, error) {
				return nil, nil
			},
		}

		productRepo := &mocks.MockProductRepository{
			GetByIDFn: func(ctx context.Context, id int64) (*domain.Product, error) {
				return nil, errors.New("product not found")
			},
		}

		service := NewOrderService(orderRepo, productRepo)

		order := &domain.Order{
			UserID:         1,
			ProductID:      1,
			IdempotencyKey: "test-key",
		}

		_, err := service.CreateOrder(ctx, order)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "product not found")
	})

	t.Run("product not active", func(t *testing.T) {
		orderRepo := &mocks.MockOrderRepository{
			GetByIdempotencyKeyFn: func(ctx context.Context, key string) (*domain.Order, error) {
				return nil, nil
			},
		}

		productRepo := &mocks.MockProductRepository{
			GetByIDFn: func(ctx context.Context, id int64) (*domain.Product, error) {
				return &domain.Product{
					ID:       1,
					IsActive: false,
				}, nil
			},
		}

		service := NewOrderService(orderRepo, productRepo)

		order := &domain.Order{
			UserID:         1,
			ProductID:      1,
			IdempotencyKey: "test-key",
		}

		_, err := service.CreateOrder(ctx, order)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "product is not available")
	})
}

func TestOrderService_ConfirmOrder(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		orderRepo := &mocks.MockOrderRepository{
			GetByIDFn: func(ctx context.Context, id int64) (*domain.Order, error) {
				return &domain.Order{
					ID:     1,
					Status: domain.OrderStatusPending,
				}, nil
			},
			UpdateStatusFn: func(ctx context.Context, id int64, status domain.OrderStatus) error {
				return nil
			},
		}

		service := NewOrderService(orderRepo, nil)

		err := service.ConfirmOrder(ctx, 1)

		require.NoError(t, err)
	})

	t.Run("order not found", func(t *testing.T) {
		orderRepo := &mocks.MockOrderRepository{
			GetByIDFn: func(ctx context.Context, id int64) (*domain.Order, error) {
				return nil, errors.New("order not found")
			},
		}

		service := NewOrderService(orderRepo, nil)

		err := service.ConfirmOrder(ctx, 1)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "order not found")
	})

	t.Run("order already paid", func(t *testing.T) {
		orderRepo := &mocks.MockOrderRepository{
			GetByIDFn: func(ctx context.Context, id int64) (*domain.Order, error) {
				return &domain.Order{
					ID:     1,
					Status: domain.OrderStatusPaid,
				}, nil
			},
		}

		service := NewOrderService(orderRepo, nil)

		err := service.ConfirmOrder(ctx, 1)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot be confirmed")
	})
}

func TestOrderService_CancelOrder(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		orderRepo := &mocks.MockOrderRepository{
			GetByIDFn: func(ctx context.Context, id int64) (*domain.Order, error) {
				return &domain.Order{
					ID:     1,
					Status: domain.OrderStatusPending,
				}, nil
			},
			UpdateStatusFn: func(ctx context.Context, id int64, status domain.OrderStatus) error {
				return nil
			},
		}

		service := NewOrderService(orderRepo, nil)

		err := service.CancelOrder(ctx, 1)

		require.NoError(t, err)
	})

	t.Run("cannot cancel paid order", func(t *testing.T) {
		orderRepo := &mocks.MockOrderRepository{
			GetByIDFn: func(ctx context.Context, id int64) (*domain.Order, error) {
				return &domain.Order{
					ID:     1,
					Status: domain.OrderStatusPaid,
				}, nil
			},
		}

		service := NewOrderService(orderRepo, nil)

		err := service.CancelOrder(ctx, 1)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot cancel paid order")
	})
}
