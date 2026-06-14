package mocks

import (
	"context"

	"github.com/benderrr/digimart/internal/domain"
	"github.com/stretchr/testify/mock"
)

type WebhookRepository struct {
	mock.Mock
}

func (m *WebhookRepository) Create(ctx context.Context, webhook *domain.WebhookDelivery) error {
	args := m.Called(ctx, webhook)
	return args.Error(0)
}

func (m *WebhookRepository) GetByID(ctx context.Context, id int64) (*domain.WebhookDelivery, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.WebhookDelivery), args.Error(1)
}

func (m *WebhookRepository) GetByEventID(ctx context.Context, eventID string) (*domain.WebhookDelivery, error) {
	args := m.Called(ctx, eventID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.WebhookDelivery), args.Error(1)
}

func (m *WebhookRepository) Update(ctx context.Context, webhook *domain.WebhookDelivery) error {
	args := m.Called(ctx, webhook)
	return args.Error(0)
}

func (m *WebhookRepository) ListPending(ctx context.Context, limit int) ([]*domain.WebhookDelivery, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.WebhookDelivery), args.Error(1)
}

func (m *WebhookRepository) ListRetryDue(ctx context.Context, limit int) ([]*domain.WebhookDelivery, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.WebhookDelivery), args.Error(1)
}
