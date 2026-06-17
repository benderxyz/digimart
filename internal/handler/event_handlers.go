package handler

import (
	"context"
	"fmt"
	"log"

	"github.com/benderrr/digimart/internal/event"
)

type OrderEventHandler struct {
	logger *log.Logger
}

func NewOrderEventHandler(logger *log.Logger) *OrderEventHandler {
	return &OrderEventHandler{
		logger: logger,
	}
}

func (h *OrderEventHandler) HandleOrderCreated(ctx context.Context, e event.Event) error {
	payload, ok := e.Payload.(event.OrderCreatedPayload)
	if !ok {
		return fmt.Errorf("invalid payload type for order.created event")
	}

	h.logger.Printf("processing order.created event: order_id=%d, user_id=%d, amount=%.2f",
		payload.OrderID, payload.UserID, payload.Amount)

	return nil
}

func (h *OrderEventHandler) HandleOrderConfirmed(ctx context.Context, e event.Event) error {
	payload, ok := e.Payload.(event.OrderConfirmedPayload)
	if !ok {
		return fmt.Errorf("invalid payload type for order.confirmed event")
	}

	h.logger.Printf("processing order.confirmed event: order_id=%d, amount=%.2f",
		payload.OrderID, payload.Amount)

	return nil
}

func (h *OrderEventHandler) HandleOrderCancelled(ctx context.Context, e event.Event) error {
	h.logger.Printf("processing order.cancelled event: %v", e.Payload)

	return nil
}

type WebhookEventHandler struct {
	logger *log.Logger
}

func NewWebhookEventHandler(logger *log.Logger) *WebhookEventHandler {
	return &WebhookEventHandler{
		logger: logger,
	}
}

func (h *WebhookEventHandler) HandleWebhookDelivery(ctx context.Context, e event.Event) error {
	payload, ok := e.Payload.(event.WebhookDeliveryPayload)
	if !ok {
		return fmt.Errorf("invalid payload type for webhook.delivery event")
	}

	h.logger.Printf("processing webhook.delivery event: order_id=%d, url=%s, event=%s",
		payload.OrderID, payload.URL, payload.Event)

	return nil
}
