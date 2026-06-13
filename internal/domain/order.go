package domain

import (
	"time"
)

type Order struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	ProductID   int64      `json:"product_id"`
	Amount      float64    `json:"amount"`
	Status      OrderStatus `json:"status"`
	IdempotencyKey string  `json:"idempotency_key"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusFailed    OrderStatus = "failed"
	OrderStatusCancelled OrderStatus = "cancelled"
)
