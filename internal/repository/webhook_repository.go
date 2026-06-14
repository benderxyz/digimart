package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/benderrr/digimart/internal/domain"
)

type WebhookRepository interface {
	Create(ctx context.Context, webhook *domain.WebhookDelivery) error
	GetByID(ctx context.Context, id int64) (*domain.WebhookDelivery, error)
	GetByEventID(ctx context.Context, eventID string) (*domain.WebhookDelivery, error)
	Update(ctx context.Context, webhook *domain.WebhookDelivery) error
	ListPending(ctx context.Context, limit int) ([]*domain.WebhookDelivery, error)
	ListRetryDue(ctx context.Context, limit int) ([]*domain.WebhookDelivery, error)
}

type PostgresWebhookRepository struct {
	db *sql.DB
}

func NewPostgresWebhookRepository(db *sql.DB) *PostgresWebhookRepository {
	return &PostgresWebhookRepository{db: db}
}

func (r *PostgresWebhookRepository) Create(ctx context.Context, webhook *domain.WebhookDelivery) error {
	query := `
		INSERT INTO webhook_deliveries (event_id, event_type, target_url, payload, status, attempts, next_retry_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		webhook.EventID,
		webhook.EventType,
		webhook.TargetURL,
		webhook.Payload,
		webhook.Status,
		webhook.Attempts,
		webhook.NextRetryAt,
	).Scan(&webhook.ID, &webhook.CreatedAt, &webhook.UpdatedAt)

	return err
}

func (r *PostgresWebhookRepository) GetByID(ctx context.Context, id int64) (*domain.WebhookDelivery, error) {
	query := `
		SELECT id, event_id, event_type, target_url, payload, status, attempts,
		       last_attempt_at, next_retry_at, response_code, error_message, created_at, updated_at
		FROM webhook_deliveries
		WHERE id = $1
	`

	webhook := &domain.WebhookDelivery{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&webhook.ID,
		&webhook.EventID,
		&webhook.EventType,
		&webhook.TargetURL,
		&webhook.Payload,
		&webhook.Status,
		&webhook.Attempts,
		&webhook.LastAttemptAt,
		&webhook.NextRetryAt,
		&webhook.ResponseCode,
		&webhook.ErrorMessage,
		&webhook.CreatedAt,
		&webhook.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return webhook, nil
}

func (r *PostgresWebhookRepository) GetByEventID(ctx context.Context, eventID string) (*domain.WebhookDelivery, error) {
	query := `
		SELECT id, event_id, event_type, target_url, payload, status, attempts,
		       last_attempt_at, next_retry_at, response_code, error_message, created_at, updated_at
		FROM webhook_deliveries
		WHERE event_id = $1
	`

	webhook := &domain.WebhookDelivery{}
	err := r.db.QueryRowContext(ctx, query, eventID).Scan(
		&webhook.ID,
		&webhook.EventID,
		&webhook.EventType,
		&webhook.TargetURL,
		&webhook.Payload,
		&webhook.Status,
		&webhook.Attempts,
		&webhook.LastAttemptAt,
		&webhook.NextRetryAt,
		&webhook.ResponseCode,
		&webhook.ErrorMessage,
		&webhook.CreatedAt,
		&webhook.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return webhook, nil
}

func (r *PostgresWebhookRepository) Update(ctx context.Context, webhook *domain.WebhookDelivery) error {
	query := `
		UPDATE webhook_deliveries
		SET status = $1, attempts = $2, last_attempt_at = $3, next_retry_at = $4,
		    response_code = $5, error_message = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		webhook.Status,
		webhook.Attempts,
		webhook.LastAttemptAt,
		webhook.NextRetryAt,
		webhook.ResponseCode,
		webhook.ErrorMessage,
		webhook.ID,
	)

	return err
}

func (r *PostgresWebhookRepository) ListPending(ctx context.Context, limit int) ([]*domain.WebhookDelivery, error) {
	query := `
		SELECT id, event_id, event_type, target_url, payload, status, attempts,
		       last_attempt_at, next_retry_at, response_code, error_message, created_at, updated_at
		FROM webhook_deliveries
		WHERE status = $1
		ORDER BY created_at ASC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, query, domain.WebhookStatusPending, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []*domain.WebhookDelivery
	for rows.Next() {
		webhook := &domain.WebhookDelivery{}
		err := rows.Scan(
			&webhook.ID,
			&webhook.EventID,
			&webhook.EventType,
			&webhook.TargetURL,
			&webhook.Payload,
			&webhook.Status,
			&webhook.Attempts,
			&webhook.LastAttemptAt,
			&webhook.NextRetryAt,
			&webhook.ResponseCode,
			&webhook.ErrorMessage,
			&webhook.CreatedAt,
			&webhook.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		webhooks = append(webhooks, webhook)
	}

	return webhooks, nil
}

func (r *PostgresWebhookRepository) ListRetryDue(ctx context.Context, limit int) ([]*domain.WebhookDelivery, error) {
	query := `
		SELECT id, event_id, event_type, target_url, payload, status, attempts,
		       last_attempt_at, next_retry_at, response_code, error_message, created_at, updated_at
		FROM webhook_deliveries
		WHERE status = $1 AND next_retry_at <= $2
		ORDER BY next_retry_at ASC
		LIMIT $3
	`

	rows, err := r.db.QueryContext(ctx, query, domain.WebhookStatusRetry, time.Now(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []*domain.WebhookDelivery
	for rows.Next() {
		webhook := &domain.WebhookDelivery{}
		err := rows.Scan(
			&webhook.ID,
			&webhook.EventID,
			&webhook.EventType,
			&webhook.TargetURL,
			&webhook.Payload,
			&webhook.Status,
			&webhook.Attempts,
			&webhook.LastAttemptAt,
			&webhook.NextRetryAt,
			&webhook.ResponseCode,
			&webhook.ErrorMessage,
			&webhook.CreatedAt,
			&webhook.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		webhooks = append(webhooks, webhook)
	}

	return webhooks, nil
}
