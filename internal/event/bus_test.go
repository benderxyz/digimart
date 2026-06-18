package event

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventBus_Subscribe(t *testing.T) {
	bus := NewEventBus()

	handler := func(ctx context.Context, e Event) error {
		return nil
	}

	bus.Subscribe(OrderCreated, handler)

	assert.Len(t, bus.handlers[OrderCreated], 1)
}

func TestEventBus_Publish(t *testing.T) {
	bus := NewEventBus()

	var callCount int32
	handler := func(ctx context.Context, e Event) error {
		atomic.AddInt32(&callCount, 1)
		return nil
	}

	bus.Subscribe(OrderCreated, handler)

	event := Event{
		ID:        "test-1",
		Type:      OrderCreated,
		Payload:   OrderCreatedPayload{OrderID: 1, UserID: 1, Amount: 100.0},
		Timestamp: time.Now(),
	}

	err := bus.Publish(context.Background(), event)
	require.NoError(t, err)

	assert.Equal(t, int32(1), atomic.LoadInt32(&callCount))
}

func TestEventBus_Publish_MultipleHandlers(t *testing.T) {
	bus := NewEventBus()

	var callCount int32
	handler1 := func(ctx context.Context, e Event) error {
		atomic.AddInt32(&callCount, 1)
		return nil
	}
	handler2 := func(ctx context.Context, e Event) error {
		atomic.AddInt32(&callCount, 1)
		return nil
	}

	bus.Subscribe(OrderCreated, handler1)
	bus.Subscribe(OrderCreated, handler2)

	event := Event{
		ID:        "test-2",
		Type:      OrderCreated,
		Payload:   OrderCreatedPayload{OrderID: 2, UserID: 2, Amount: 200.0},
		Timestamp: time.Now(),
	}

	err := bus.Publish(context.Background(), event)
	require.NoError(t, err)

	assert.Equal(t, int32(2), atomic.LoadInt32(&callCount))
}

func TestEventBus_Publish_HandlerError(t *testing.T) {
	bus := NewEventBus()

	handler := func(ctx context.Context, e Event) error {
		return errors.New("handler error")
	}

	bus.Subscribe(OrderCreated, handler)

	event := Event{
		ID:        "test-3",
		Type:      OrderCreated,
		Payload:   OrderCreatedPayload{OrderID: 3, UserID: 3, Amount: 300.0},
		Timestamp: time.Now(),
	}

	err := bus.Publish(context.Background(), event)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "handler error")
}

func TestEventBus_Publish_DifferentEventTypes(t *testing.T) {
	bus := NewEventBus()

	var orderCreatedCount int32
	var orderConfirmedCount int32

	orderCreatedHandler := func(ctx context.Context, e Event) error {
		atomic.AddInt32(&orderCreatedCount, 1)
		return nil
	}
	orderConfirmedHandler := func(ctx context.Context, e Event) error {
		atomic.AddInt32(&orderConfirmedCount, 1)
		return nil
	}

	bus.Subscribe(OrderCreated, orderCreatedHandler)
	bus.Subscribe(OrderConfirmed, orderConfirmedHandler)

	event1 := Event{
		ID:        "test-4",
		Type:      OrderCreated,
		Payload:   OrderCreatedPayload{OrderID: 4, UserID: 4, Amount: 400.0},
		Timestamp: time.Now(),
	}

	event2 := Event{
		ID:        "test-5",
		Type:      OrderConfirmed,
		Payload:   OrderConfirmedPayload{OrderID: 5, Amount: 500.0},
		Timestamp: time.Now(),
	}

	err := bus.Publish(context.Background(), event1)
	require.NoError(t, err)

	err = bus.Publish(context.Background(), event2)
	require.NoError(t, err)

	assert.Equal(t, int32(1), atomic.LoadInt32(&orderCreatedCount))
	assert.Equal(t, int32(1), atomic.LoadInt32(&orderConfirmedCount))
}
