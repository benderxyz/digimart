package worker

import (
	"context"
	"errors"
	"log"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/benderrr/digimart/internal/event"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPool_Start(t *testing.T) {
	logger := log.New(os.Stdout, "[test] ", log.LstdFlags)
	var processedCount int32

	handler := func(ctx context.Context, e event.Event) error {
		atomic.AddInt32(&processedCount, 1)
		return nil
	}

	pool := NewPool(3, 10, handler, logger)
	pool.Start()

	// Отправляем задачи
	for i := 0; i < 5; i++ {
		pool.Submit(event.Event{
			ID:        "test-1",
			Type:      event.OrderCreated,
			Payload:   event.OrderCreatedPayload{OrderID: int64(i)},
			Timestamp: time.Now(),
		})
	}

	// Даем время на обработку
	time.Sleep(100 * time.Millisecond)

	pool.Stop()

	assert.Equal(t, int32(5), atomic.LoadInt32(&processedCount))
}

func TestPool_Stop(t *testing.T) {
	logger := log.New(os.Stdout, "[test] ", log.LstdFlags)

	handler := func(ctx context.Context, e event.Event) error {
		return nil
	}

	pool := NewPool(2, 10, handler, logger)
	pool.Start()

	// Не должно зависнуть
	done := make(chan struct{})
	go func() {
		pool.Stop()
		close(done)
	}()

	select {
	case <-done:
		// Успешно остановился
	case <-time.After(2 * time.Second):
		t.Fatal("pool stop timed out")
	}
}

func TestPool_HandlerError(t *testing.T) {
	logger := log.New(os.Stdout, "[test] ", log.LstdFlags)
	var processedCount int32

	handler := func(ctx context.Context, e event.Event) error {
		atomic.AddInt32(&processedCount, 1)
		if atomic.LoadInt32(&processedCount) == 2 {
			return errors.New("test error")
		}
		return nil
	}

	pool := NewPool(2, 10, handler, logger)
	pool.Start()

	// Отправляем задачи
	for i := 0; i < 3; i++ {
		pool.Submit(event.Event{
			ID:        "test-2",
			Type:      event.OrderCreated,
			Payload:   event.OrderCreatedPayload{OrderID: int64(i)},
			Timestamp: time.Now(),
		})
	}

	time.Sleep(100 * time.Millisecond)
	pool.Stop()

	// Все задачи должны быть обработаны, даже если одна вернула ошибку
	assert.Equal(t, int32(3), atomic.LoadInt32(&processedCount))
}

func TestPool_ConcurrentProcessing(t *testing.T) {
	logger := log.New(os.Stdout, "[test] ", log.LstdFlags)
	var processedCount int32

	handler := func(ctx context.Context, e event.Event) error {
		time.Sleep(10 * time.Millisecond) // Имитация работы
		atomic.AddInt32(&processedCount, 1)
		return nil
	}

	pool := NewPool(5, 20, handler, logger)
	pool.Start()

	// Отправляем 10 задач
	for i := 0; i < 10; i++ {
		pool.Submit(event.Event{
			ID:        "test-3",
			Type:      event.OrderCreated,
			Payload:   event.OrderCreatedPayload{OrderID: int64(i)},
			Timestamp: time.Now(),
		})
	}

	time.Sleep(200 * time.Millisecond)
	pool.Stop()

	require.Equal(t, int32(10), atomic.LoadInt32(&processedCount))
}
