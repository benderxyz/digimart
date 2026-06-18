package event

import (
	"time"
)

type EventType string

const (
	OrderCreated        EventType = "order.created"
	OrderConfirmed      EventType = "order.confirmed"
	OrderCancelled      EventType = "order.cancelled"
	PaymentProcessed    EventType = "payment.processed"
	PaymentFailed       EventType = "payment.failed"
	WebhookDelivery     EventType = "webhook.delivery"
)

type Event struct {
	ID        string      `json:"id"`
	Type      EventType   `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
	Retries   int         `json:"retries"`
}

type OrderCreatedPayload struct {
	OrderID   int64   `json:"order_id"`
	UserID    int64   `json:"user_id"`
	ProductID int64   `json:"product_id"`
	Amount    float64 `json:"amount"`
}

type OrderConfirmedPayload struct {
	OrderID int64   `json:"order_id"`
	Amount  float64 `json:"amount"`
}

type WebhookDeliveryPayload struct {
	OrderID  int64  `json:"order_id"`
	URL      string `json:"url"`
	Event    string `json:"event"`
	Payload  string `json:"payload"`
}
