package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Qwantum911/masterme/internal/model"
)

const testUsersSchema = `
CREATE TABLE IF NOT EXISTS users (
	id UUID PRIMARY KEY,
	phone VARCHAR(32) NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role VARCHAR(16) NOT NULL CHECK (role IN ('client', 'master')),
	name VARCHAR(100),
	avatar TEXT,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`

func TestUserRepositoryIntegrationCreateAndGetUserByPhone(t *testing.T) {
	db := newPostgresTestDB(t)
	repo := NewUserRepository(db)
	ctx := context.Background()

	user := &model.User{
		ID:           uuid.New(),
		Phone:        "+998901234567",
		PasswordHash: "$2a$10$hashed-password",
		Role:         model.RoleClient,
	}

	err := repo.CreateUser(ctx, user)
	require.NoError(t, err)
	assert.False(t, user.CreatedAt.IsZero())
	assert.False(t, user.UpdatedAt.IsZero())

	found, err := repo.GetUserByPhone(ctx, "+998901234567")
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, user.ID, found.ID)
	assert.Equal(t, "+998901234567", found.Phone)
	assert.Equal(t, "$2a$10$hashed-password", found.PasswordHash)
	assert.Equal(t, model.RoleClient, found.Role)
	assert.Empty(t, found.Name)
	assert.Empty(t, found.Avatar)
}

func TestUserRepositoryIntegrationGetUserByIDAndUpdateProfile(t *testing.T) {
	db := newPostgresTestDB(t)
	repo := NewUserRepository(db)
	ctx := context.Background()

	user := &model.User{
		ID:           uuid.New(),
		Phone:        "+998901234568",
		PasswordHash: "$2a$10$hashed-password",
		Role:         model.RoleMaster,
	}

	require.NoError(t, repo.CreateUser(ctx, user))
	require.NoError(t, repo.UpdateProfile(ctx, user.ID, "Ali", "https://cdn.example/avatar.jpg"))

	found, err := repo.GetUserByID(ctx, user.ID)
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, user.ID, found.ID)
	assert.Equal(t, "Ali", found.Name)
	assert.Equal(t, "https://cdn.example/avatar.jpg", found.Avatar)
}

func TestUserRepositoryIntegrationUpdateProfileMissingUser(t *testing.T) {
	db := newPostgresTestDB(t)
	repo := NewUserRepository(db)

	err := repo.UpdateProfile(context.Background(), uuid.New(), "Ali", "avatar")

	require.ErrorIs(t, err, ErrUserNotFound)
}

func TestUserRepositoryIntegrationDuplicatePhone(t *testing.T) {
	db := newPostgresTestDB(t)
	repo := NewUserRepository(db)
	ctx := context.Background()

	firstUser := &model.User{
		ID:           uuid.New(),
		Phone:        "+998901234567",
		PasswordHash: "$2a$10$hashed-password",
		Role:         model.RoleClient,
	}
	secondUser := &model.User{
		ID:           uuid.New(),
		Phone:        "+998901234567",
		PasswordHash: "$2a$10$another-hash",
		Role:         model.RoleMaster,
	}

	require.NoError(t, repo.CreateUser(ctx, firstUser))

	err := repo.CreateUser(ctx, secondUser)
	require.ErrorIs(t, err, ErrDuplicateUser)
}

func TestUserRepositoryIntegrationGetUserByPhoneNotFound(t *testing.T) {
	db := newPostgresTestDB(t)
	repo := NewUserRepository(db)

	found, err := repo.GetUserByPhone(context.Background(), "+998900000000")

	require.ErrorIs(t, err, ErrUserNotFound)
	assert.Nil(t, found)
}

func TestUserRepositoryIntegrationSQLInjectionPhoneIsData(t *testing.T) {
	db := newPostgresTestDB(t)
	repo := NewUserRepository(db)
	ctx := context.Background()
	injectionPhone := "+1';DROP TABLE users;--"

	user := &model.User{
		ID:           uuid.New(),
		Phone:        injectionPhone,
		PasswordHash: "$2a$10$hashed-password",
		Role:         model.RoleClient,
	}

	require.NoError(t, repo.CreateUser(ctx, user))

	found, err := repo.GetUserByPhone(ctx, injectionPhone)
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, injectionPhone, found.Phone)

	var tableName string
	err = db.GetContext(ctx, &tableName, `SELECT to_regclass('public.users')::text`)
	require.NoError(t, err)
	assert.Equal(t, "users", tableName)
}

func TestUserRepositoryIntegrationInvalidRole(t *testing.T) {
	db := newPostgresTestDB(t)
	repo := NewUserRepository(db)

	err := repo.CreateUser(context.Background(), &model.User{
		ID:           uuid.New(),
		Phone:        "+998901234567",
		PasswordHash: "$2a$10$hashed-password",
		Role:         "admin",
	})

	require.Error(t, err)
	assert.False(t, errors.Is(err, ErrDuplicateUser))
}

func newPostgresTestDB(t *testing.T) *sqlx.DB {
	t.Helper()
	testcontainers.SkipIfProviderIsNotHealthy(t)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)

	container, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("masterme_test"),
		postgres.WithUsername("masterme"),
		postgres.WithPassword("masterme"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp")),
	)
	require.NoError(t, err)
	testcontainers.CleanupContainer(t, container)

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := sqlx.ConnectContext(ctx, "postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, db.Close())
	})

	_, err = db.ExecContext(ctx, testUsersSchema)
	require.NoError(t, err)

	return db
}
