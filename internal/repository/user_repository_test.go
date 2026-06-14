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

func TestPostgresUserRepository_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	user := &domain.User{
		Email: "test@example.com",
		Name:  "Test User",
		Role:  domain.RoleBuyer,
	}

	now := time.Now()
	mock.ExpectQuery(`INSERT INTO users`).
		WithArgs(user.Email, user.Name, user.Role).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(int64(1), now, now))

	err = repo.Create(context.Background(), user)
	require.NoError(t, err)
	assert.Equal(t, int64(1), user.ID)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresUserRepository_GetByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	now := time.Now()
	mock.ExpectQuery(`SELECT .* FROM users WHERE id = \$1`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "name", "role", "created_at", "updated_at"}).
			AddRow(int64(1), "test@example.com", "Test User", domain.RoleBuyer, now, now))

	user, err := repo.GetByID(context.Background(), 1)
	require.NoError(t, err)
	assert.Equal(t, int64(1), user.ID)
	assert.Equal(t, "test@example.com", user.Email)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresUserRepository_GetByID_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	mock.ExpectQuery(`SELECT .* FROM users WHERE id = \$1`).
		WithArgs(int64(999)).
		WillReturnError(sqlmock.ErrCancelled)

	user, err := repo.GetByID(context.Background(), 999)
	assert.Error(t, err)
	assert.Nil(t, user)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresUserRepository_GetByEmail(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	now := time.Now()
	mock.ExpectQuery(`SELECT .* FROM users WHERE email = \$1`).
		WithArgs("test@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "name", "role", "created_at", "updated_at"}).
			AddRow(int64(1), "test@example.com", "Test User", domain.RoleBuyer, now, now))

	user, err := repo.GetByEmail(context.Background(), "test@example.com")
	require.NoError(t, err)
	assert.Equal(t, "test@example.com", user.Email)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresUserRepository_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	user := &domain.User{
		ID:    1,
		Email: "updated@example.com",
		Name:  "Updated User",
		Role:  domain.RoleSeller,
	}

	mock.ExpectExec(`UPDATE users`).
		WithArgs(user.Email, user.Name, user.Role, user.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Update(context.Background(), user)
	require.NoError(t, err)

	require.NoError(t, mock.ExpectationsWereMet())
}
