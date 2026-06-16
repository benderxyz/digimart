package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/benderrr/digimart/internal/circuitbreaker"
	"github.com/benderrr/digimart/internal/domain"
	"github.com/benderrr/digimart/internal/repository"
)

type WebhookService struct {
	repo           repository.WebhookRepository
	client         *http.Client
	circuitBreaker *circuitbreaker.CircuitBreaker
	logger         *log.Logger
}

func NewWebhookService(repo repository.WebhookRepository, logger *log.Logger) *WebhookService {
	return &WebhookService{
		repo: repo,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		circuitBreaker: circuitbreaker.New(circuitbreaker.Config{
			MaxFailures:      5,
			Timeout:          60 * time.Second,
			HalfOpenMaxCalls: 3,
		}),
		logger: logger,
	}
}

func (s *WebhookService) Schedule(ctx context.Context, eventID, eventType, targetURL string, payload interface{}) error {
	existing, err := s.repo.GetByEventID(ctx, eventID)
	if err != nil {
		return fmt.Errorf("failed to check existing webhook: %w", err)
	}

	if existing != nil {
		s.logger.Printf("webhook already scheduled for event %s, skipping", eventID)
		return nil
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	webhook := &domain.WebhookDelivery{
		EventID:     eventID,
		EventType:   eventType,
		TargetURL:   targetURL,
		Payload:     string(payloadJSON),
		Status:      domain.WebhookStatusPending,
		Attempts:    0,
		NextRetryAt: time.Now(),
	}

	if err := s.repo.Create(ctx, webhook); err != nil {
		return fmt.Errorf("failed to create webhook delivery: %w", err)
	}

	s.logger.Printf("webhook scheduled: event_id=%s, target=%s", eventID, targetURL)
	return nil
}

func (s *WebhookService) Deliver(ctx context.Context, webhookID int64) error {
	webhook, err := s.repo.GetByID(ctx, webhookID)
	if err != nil {
		return fmt.Errorf("failed to get webhook: %w", err)
	}

	if webhook == nil {
		return fmt.Errorf("webhook not found: %d", webhookID)
	}

	webhook.Attempts++
	webhook.LastAttemptAt = time.Now()

	var deliveryErr error
	err = s.circuitBreaker.Execute(func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook.TargetURL, bytes.NewBufferString(webhook.Payload))
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Webhook-Event", webhook.EventType)
		req.Header.Set("X-Webhook-ID", webhook.EventID)

		resp, err := s.client.Do(req)
		if err != nil {
			return fmt.Errorf("request failed: %w", err)
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)

		webhook.ResponseCode = resp.StatusCode

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			webhook.Status = domain.WebhookStatusSuccess
			s.logger.Printf("webhook delivered successfully: id=%d, status=%d", webhookID, resp.StatusCode)
			return nil
		} else if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			webhook.Status = domain.WebhookStatusFailed
			webhook.ErrorMessage = fmt.Sprintf("client error: %d, body: %s", resp.StatusCode, string(body))
			s.logger.Printf("webhook failed with client error: id=%d, status=%d", webhookID, resp.StatusCode)
			return nil
		} else {
			return fmt.Errorf("server error: %d, body: %s", resp.StatusCode, string(body))
		}
	})

	if err == circuitbreaker.ErrCircuitOpen {
		s.logger.Printf("circuit breaker open, skipping webhook delivery: id=%d", webhookID)
		return s.handleDeliveryError(ctx, webhook, fmt.Errorf("circuit breaker is open"))
	}

	if err != nil {
		deliveryErr = err
		return s.handleDeliveryError(ctx, webhook, deliveryErr)
	}

	return s.repo.Update(ctx, webhook)
}

func (s *WebhookService) handleDeliveryError(ctx context.Context, webhook *domain.WebhookDelivery, err error) error {
	webhook.ErrorMessage = err.Error()

	maxAttempts := 10
	if webhook.Attempts >= maxAttempts {
		webhook.Status = domain.WebhookStatusFailed
		s.logger.Printf("webhook max retries exceeded: id=%d, attempts=%d", webhook.ID, webhook.Attempts)
	} else {
		webhook.Status = domain.WebhookStatusRetry
		backoff := s.calculateBackoff(webhook.Attempts)
		webhook.NextRetryAt = time.Now().Add(backoff)
		s.logger.Printf("webhook retry scheduled: id=%d, attempt=%d, backoff=%v", webhook.ID, webhook.Attempts, backoff)
	}

	return s.repo.Update(ctx, webhook)
}

func (s *WebhookService) calculateBackoff(attempt int) time.Duration {
	baseDelay := time.Second
	delay := baseDelay * time.Duration(1<<uint(attempt-1))

	maxDelay := 10 * time.Minute
	if delay > maxDelay {
		delay = maxDelay
	}

	jitter := time.Duration(float64(delay) * 0.25 * (rand.Float64()*2 - 1))
	delay += jitter

	return delay
}

func (s *WebhookService) ProcessPending(ctx context.Context, limit int) error {
	webhooks, err := s.repo.ListPending(ctx, limit)
	if err != nil {
		return fmt.Errorf("failed to list pending webhooks: %w", err)
	}

	for _, webhook := range webhooks {
		if err := s.Deliver(ctx, webhook.ID); err != nil {
			s.logger.Printf("failed to deliver webhook %d: %v", webhook.ID, err)
		}
	}

	return nil
}

func (s *WebhookService) ProcessRetry(ctx context.Context, limit int) error {
	webhooks, err := s.repo.ListRetryDue(ctx, limit)
	if err != nil {
		return fmt.Errorf("failed to list retry webhooks: %w", err)
	}

	for _, webhook := range webhooks {
		if err := s.Deliver(ctx, webhook.ID); err != nil {
			s.logger.Printf("failed to retry webhook %d: %v", webhook.ID, err)
		}
	}

	return nil
}
