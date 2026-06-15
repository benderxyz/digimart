package service

import (
	"context"
	"fmt"

	"github.com/benderrr/digimart/internal/domain"
	"github.com/benderrr/digimart/internal/repository"
)

type OrderService struct {
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
}

func NewOrderService(
	orderRepo repository.OrderRepository,
	productRepo repository.ProductRepository,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, order *domain.Order) (*domain.Order, error) {
	if order.UserID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}
	if order.ProductID <= 0 {
		return nil, fmt.Errorf("invalid product ID")
	}
	if order.IdempotencyKey == "" {
		return nil, fmt.Errorf("idempotency key is required")
	}

	existingOrder, err := s.orderRepo.GetByIdempotencyKey(ctx, order.IdempotencyKey)
	if err == nil && existingOrder != nil {
		return existingOrder, nil
	}

	product, err := s.productRepo.GetByID(ctx, order.ProductID)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}
	if !product.IsActive {
		return nil, fmt.Errorf("product is not available")
	}

	order.Amount = product.Price
	order.Status = domain.OrderStatusPending

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return order, nil
}

func (s *OrderService) GetOrder(ctx context.Context, id int64) (*domain.Order, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid order ID")
	}

	return s.orderRepo.GetByID(ctx, id)
}

func (s *OrderService) ListOrdersByUser(ctx context.Context, userID int64, limit, offset int) ([]*domain.Order, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	return s.orderRepo.ListByUserID(ctx, userID, limit, offset)
}

func (s *OrderService) ConfirmOrder(ctx context.Context, orderID int64) error {
	if orderID <= 0 {
		return fmt.Errorf("invalid order ID")
	}

	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("order not found: %w", err)
	}

	if order.Status != domain.OrderStatusPending {
		return fmt.Errorf("order cannot be confirmed in current status: %s", order.Status)
	}

	return s.orderRepo.UpdateStatus(ctx, orderID, domain.OrderStatusPaid)
}

func (s *OrderService) CancelOrder(ctx context.Context, orderID int64) error {
	if orderID <= 0 {
		return fmt.Errorf("invalid order ID")
	}

	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("order not found: %w", err)
	}

	if order.Status == domain.OrderStatusPaid {
		return fmt.Errorf("cannot cancel paid order")
	}

	return s.orderRepo.UpdateStatus(ctx, orderID, domain.OrderStatusCancelled)
}
