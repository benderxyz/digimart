package domain

import (
	"time"
)

type WebhookDelivery struct {
	ID             int64     `json:"id"`
	EventID        string    `json:"event_id"`
	EventType      string    `json:"event_type"`
	TargetURL      string    `json:"target_url"`
	Payload        string    `json:"payload"`
	Status         string    `json:"status"`
	Attempts       int       `json:"attempts"`
	LastAttemptAt  time.Time `json:"last_attempt_at"`
	NextRetryAt    time.Time `json:"next_retry_at"`
	ResponseCode   int       `json:"response_code"`
	ErrorMessage   string    `json:"error_message"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

const (
	WebhookStatusPending   = "pending"
	WebhookStatusSuccess   = "success"
	WebhookStatusFailed    = "failed"
	WebhookStatusRetry     = "retry"
)
