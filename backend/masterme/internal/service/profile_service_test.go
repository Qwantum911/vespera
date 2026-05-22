package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
)

type fakeProfileStore struct {
	getErr    error
	updateErr error
	user      *model.User
	updates   []model.UpdateProfileRequest
}

func (f *fakeProfileStore) GetUserByID(_ context.Context, userID uuid.UUID) (*model.User, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.user == nil || f.user.ID != userID {
		return nil, repository.ErrUserNotFound
	}
	cp := *f.user
	return &cp, nil
}

func (f *fakeProfileStore) UpdateProfile(_ context.Context, userID uuid.UUID, name string, avatar string) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	if f.user == nil || f.user.ID != userID {
		return repository.ErrUserNotFound
	}
	f.user.Name = name
	f.user.Avatar = avatar
	f.updates = append(f.updates, model.UpdateProfileRequest{Name: name, Avatar: avatar})
	return nil
}

func TestProfileServiceGetProfileSuccess(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	store := &fakeProfileStore{user: profileTestUser(userID)}
	svc := NewProfileService(store)

	got, err := svc.GetProfile(context.Background(), userID)

	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, userID, got.ID)
	assert.Equal(t, "+998901234567", got.Phone)
	assert.Equal(t, model.RoleMaster, got.Role)
	assert.Equal(t, "Ali", got.Name)
	assert.Equal(t, "https://cdn.example/avatar.jpg", got.Avatar)
}

func TestProfileServiceUpdateProfileSuccess(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	store := &fakeProfileStore{user: profileTestUser(userID)}
	svc := NewProfileService(store)

	got, err := svc.UpdateProfile(context.Background(), userID, model.UpdateProfileRequest{
		Name:   "  Vali  ",
		Avatar: "  https://cdn.example/new.jpg  ",
	})

	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Vali", got.Name)
	assert.Equal(t, "https://cdn.example/new.jpg", got.Avatar)
	require.Len(t, store.updates, 1)
	assert.Equal(t, "Vali", store.updates[0].Name)
}

func TestProfileServiceUpdateProfileNameTooLong(t *testing.T) {
	t.Parallel()

	store := &fakeProfileStore{user: profileTestUser(uuid.New())}
	svc := NewProfileService(store)

	got, err := svc.UpdateProfile(context.Background(), store.user.ID, model.UpdateProfileRequest{
		Name: string(make([]rune, 101)),
	})

	require.ErrorIs(t, err, ErrProfileNameTooLong)
	assert.Nil(t, got)
	assert.Empty(t, store.updates)
}

func TestProfileServiceNotFound(t *testing.T) {
	t.Parallel()

	store := &fakeProfileStore{getErr: repository.ErrUserNotFound}
	svc := NewProfileService(store)

	got, err := svc.GetProfile(context.Background(), uuid.New())

	require.ErrorIs(t, err, repository.ErrUserNotFound)
	assert.Nil(t, got)
}

func TestProfileServiceRepositoryError(t *testing.T) {
	t.Parallel()

	store := &fakeProfileStore{getErr: errors.New("db down")}
	svc := NewProfileService(store)

	got, err := svc.GetProfile(context.Background(), uuid.New())

	require.Error(t, err)
	assert.Nil(t, got)
}

func profileTestUser(userID uuid.UUID) *model.User {
	return &model.User{
		ID:           userID,
		Phone:        "+998901234567",
		PasswordHash: "$2a$10$hash",
		Role:         model.RoleMaster,
		Name:         "Ali",
		Avatar:       "https://cdn.example/avatar.jpg",
		CreatedAt:    time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt:    time.Date(2026, 5, 1, 12, 1, 0, 0, time.UTC),
	}
}
