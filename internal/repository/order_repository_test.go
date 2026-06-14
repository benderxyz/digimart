package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/benderrr/digimart/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostgresOrderRepository_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresOrderRepository(db)

	order := &domain.Order{
		UserID:         1,
		ProductID:      100,
		Amount:         99.99,
		Status:         domain.OrderStatusPending,
		IdempotencyKey: "unique-key-123",
	}

	now := time.Now()
	mock.ExpectQuery(`INSERT INTO orders`).
		WithArgs(order.UserID, order.ProductID, order.Amount, order.Status, order.IdempotencyKey).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(int64(1), now, now))

	err = repo.Create(context.Background(), order)
	require.NoError(t, err)
	assert.Equal(t, int64(1), order.ID)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresOrderRepository_GetByIdempotencyKey(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresOrderRepository(db)

	now := time.Now()
	mock.ExpectQuery(`SELECT .* FROM orders WHERE idempotency_key = \$1`).
		WithArgs("unique-key-123").
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "product_id", "amount", "status", "idempotency_key", "created_at", "updated_at"}).
			AddRow(int64(1), int64(1), int64(100), 99.99, domain.OrderStatusPending, "unique-key-123", now, now))

	order, err := repo.GetByIdempotencyKey(context.Background(), "unique-key-123")
	require.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, "unique-key-123", order.IdempotencyKey)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresOrderRepository_GetByIdempotencyKey_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresOrderRepository(db)

	mock.ExpectQuery(`SELECT .* FROM orders WHERE idempotency_key = \$1`).
		WithArgs("non-existent-key").
		WillReturnError(sqlmock.ErrCancelled)

	order, err := repo.GetByIdempotencyKey(context.Background(), "non-existent-key")
	assert.Error(t, err)
	assert.Nil(t, order)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresOrderRepository_UpdateStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresOrderRepository(db)

	mock.ExpectExec(`UPDATE orders SET status = \$1`).
		WithArgs(domain.OrderStatusPaid, int64(1)).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.UpdateStatus(context.Background(), 1, domain.OrderStatusPaid)
	require.NoError(t, err)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresOrderRepository_ListByUserID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresOrderRepository(db)

	now := time.Now()
	mock.ExpectQuery(`SELECT .* FROM orders WHERE user_id = \$1`).
		WithArgs(int64(1), 10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "product_id", "amount", "status", "idempotency_key", "created_at", "updated_at"}).
			AddRow(int64(1), int64(1), int64(100), 99.99, domain.OrderStatusPaid, "key-1", now, now).
			AddRow(int64(2), int64(1), int64(101), 49.99, domain.OrderStatusPending, "key-2", now, now))

	orders, err := repo.ListByUserID(context.Background(), 1, 10, 0)
	require.NoError(t, err)
	assert.Len(t, orders, 2)
	assert.Equal(t, int64(1), orders[0].ID)
	assert.Equal(t, int64(2), orders[1].ID)

	require.NoError(t, mock.ExpectationsWereMet())
}
