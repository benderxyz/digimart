package service

import (
	"context"
	"errors"
	"log"
	"os"
	"testing"
	"time"

	"github.com/benderrr/digimart/internal/domain"
	"github.com/benderrr/digimart/internal/repository/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestWebhookService_Schedule_Deduplication(t *testing.T) {
	logger := log.New(os.Stdout, "[test] ", log.LstdFlags)
	repo := new(mocks.WebhookRepository)
	service := NewWebhookService(repo, logger)

	ctx := context.Background()
	eventID := "event-123"
	eventType := "order.created"
	targetURL := "https://example.com/webhook"
	payload := map[string]interface{}{"order_id": 1}

	// Тест: webhook уже существует
	repo.On("GetByEventID", ctx, eventID).Return(&domain.WebhookDelivery{
		ID:      1,
		EventID: eventID,
	}, nil).Once()

	err := service.Schedule(ctx, eventID, eventType, targetURL, payload)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestWebhookService_Schedule_NewWebhook(t *testing.T) {
	logger := log.New(os.Stdout, "[test] ", log.LstdFlags)
	repo := new(mocks.WebhookRepository)
	service := NewWebhookService(repo, logger)

	ctx := context.Background()
	eventID := "event-456"
	eventType := "order.created"
	targetURL := "https://example.com/webhook"
	payload := map[string]interface{}{"order_id": 2}

	// Тест: webhook не существует
	repo.On("GetByEventID", ctx, eventID).Return(nil, nil).Once()
	repo.On("Create", ctx, mock.AnythingOfType("*domain.WebhookDelivery")).Return(nil).Once()

	err := service.Schedule(ctx, eventID, eventType, targetURL, payload)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestWebhookService_CalculateBackoff(t *testing.T) {
	logger := log.New(os.Stdout, "[test] ", log.LstdFlags)
	repo := new(mocks.WebhookRepository)
	service := NewWebhookService(repo, logger)

	tests := []struct {
		attempt  int
		expected time.Duration
	}{
		{1, 1 * time.Second},
		{2, 2 * time.Second},
		{3, 4 * time.Second},
		{4, 8 * time.Second},
		{5, 16 * time.Second},
		{6, 32 * time.Second},
		{7, 64 * time.Second},
		{8, 128 * time.Second},
		{9, 256 * time.Second},
		{10, 512 * time.Second},
		{11, 10 * time.Minute}, // capped at max
	}

	for _, tt := range tests {
		result := service.calculateBackoff(tt.attempt)
		assert.Equal(t, tt.expected, result, "attempt %d", tt.attempt)
	}
}

func TestWebhookService_HandleDeliveryError_MaxRetries(t *testing.T) {
	logger := log.New(os.Stdout, "[test] ", log.LstdFlags)
	repo := new(mocks.WebhookRepository)
	service := NewWebhookService(repo, logger)

	ctx := context.Background()
	webhook := &domain.WebhookDelivery{
		ID:       1,
		Attempts: 10, // max attempts reached
	}

	repo.On("Update", ctx, webhook).Return(nil).Once()

	err := service.handleDeliveryError(ctx, webhook, errors.New("test error"))

	assert.NoError(t, err)
	assert.Equal(t, domain.WebhookStatusFailed, webhook.Status)
	repo.AssertExpectations(t)
}

func TestWebhookService_HandleDeliveryError_RetryWithBackoff(t *testing.T) {
	logger := log.New(os.Stdout, "[test] ", log.LstdFlags)
	repo := new(mocks.WebhookRepository)
	service := NewWebhookService(repo, logger)

	ctx := context.Background()
	webhook := &domain.WebhookDelivery{
		ID:       1,
		Attempts: 3,
	}

	repo.On("Update", ctx, webhook).Return(nil).Once()

	err := service.handleDeliveryError(ctx, webhook, errors.New("test error"))

	assert.NoError(t, err)
	assert.Equal(t, domain.WebhookStatusRetry, webhook.Status)
	assert.True(t, webhook.NextRetryAt.After(time.Now()))
	repo.AssertExpectations(t)
}
