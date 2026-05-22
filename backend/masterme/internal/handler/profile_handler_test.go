package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authmiddleware "github.com/Qwantum911/masterme/internal/middleware"
	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
	"github.com/Qwantum911/masterme/internal/service"
)

type profileHandlerFakeStore struct {
	getErr    error
	updateErr error
	user      *model.User
}

func (f *profileHandlerFakeStore) GetUserByID(_ context.Context, userID uuid.UUID) (*model.User, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.user == nil || f.user.ID != userID {
		return nil, repository.ErrUserNotFound
	}
	cp := *f.user
	return &cp, nil
}

func (f *profileHandlerFakeStore) UpdateProfile(_ context.Context, userID uuid.UUID, name string, avatar string) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	if f.user == nil || f.user.ID != userID {
		return repository.ErrUserNotFound
	}
	f.user.Name = name
	f.user.Avatar = avatar
	return nil
}

func profileRouterWithStore(store *profileHandlerFakeStore) chi.Router {
	svc := service.NewProfileService(store)
	h := NewProfileHandler(svc)
	r := chi.NewRouter()
	h.RegisterRoutes(r)
	return r
}

func TestProfileHandlerGetSuccess(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	store := &profileHandlerFakeStore{user: profileHandlerTestUser(userID)}
	req := httptest.NewRequest(http.MethodGet, "/profile", http.NoBody)
	req = req.WithContext(authmiddleware.WithTestUser(context.Background(), userID, model.RoleMaster))
	rec := httptest.NewRecorder()

	profileRouterWithStore(store).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var resp model.ProfileResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.Equal(t, userID, resp.ID)
	assert.Equal(t, "Ali", resp.Name)
	assert.Equal(t, "https://cdn.example/avatar.jpg", resp.Avatar)
}

func TestProfileHandlerGetMissingUserContext(t *testing.T) {
	t.Parallel()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/profile", http.NoBody)

	profileRouterWithStore(&profileHandlerFakeStore{}).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusUnauthorized, "unauthorized")
}

func TestProfileHandlerUpdateSuccess(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	store := &profileHandlerFakeStore{user: profileHandlerTestUser(userID)}
	body := `{"name":"Vali","avatar":"https://cdn.example/new.jpg"}`
	req := httptest.NewRequest(http.MethodPut, "/profile", bytes.NewBufferString(body))
	req = req.WithContext(authmiddleware.WithTestUser(context.Background(), userID, model.RoleMaster))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	profileRouterWithStore(store).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var resp model.ProfileResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.Equal(t, "Vali", resp.Name)
	assert.Equal(t, "https://cdn.example/new.jpg", resp.Avatar)
}

func TestProfileHandlerUpdateBadJSON(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	req := httptest.NewRequest(http.MethodPut, "/profile", bytes.NewBufferString(`{"name"`))
	req = req.WithContext(authmiddleware.WithTestUser(context.Background(), userID, model.RoleClient))
	rec := httptest.NewRecorder()

	profileRouterWithStore(&profileHandlerFakeStore{user: profileHandlerTestUser(userID)}).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusBadRequest, "invalid json body")
}

func TestProfileHandlerUpdateNameTooLong(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	body := `{"name":"` + strings.Repeat("a", 101) + `","avatar":""}`
	req := httptest.NewRequest(http.MethodPut, "/profile", bytes.NewBufferString(body))
	req = req.WithContext(authmiddleware.WithTestUser(context.Background(), userID, model.RoleClient))
	rec := httptest.NewRecorder()

	profileRouterWithStore(&profileHandlerFakeStore{user: profileHandlerTestUser(userID)}).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusBadRequest, service.ErrProfileNameTooLong.Error())
}

func TestProfileHandlerRepositoryError(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/profile", http.NoBody)
	req = req.WithContext(authmiddleware.WithTestUser(context.Background(), userID, model.RoleClient))
	rec := httptest.NewRecorder()

	profileRouterWithStore(&profileHandlerFakeStore{getErr: errors.New("db down")}).ServeHTTP(rec, req)

	assertErrorResponse(t, rec, http.StatusInternalServerError, "internal server error")
}

func profileHandlerTestUser(userID uuid.UUID) *model.User {
	return &model.User{
		ID:        userID,
		Phone:     "+998901234567",
		Role:      model.RoleMaster,
		Name:      "Ali",
		Avatar:    "https://cdn.example/avatar.jpg",
		CreatedAt: time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 5, 1, 12, 1, 0, 0, time.UTC),
	}
}
