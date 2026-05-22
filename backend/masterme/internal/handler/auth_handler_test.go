package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
	"github.com/Qwantum911/masterme/internal/service"
)

type registerUserStore struct {
	createErr error
	getErr    error
	user      *model.User
}

func (s *registerUserStore) CreateUser(_ context.Context, user *model.User) error {
	if s.createErr == nil {
		copied := *user
		s.user = &copied
	}
	return s.createErr
}

func (s *registerUserStore) GetUserByPhone(_ context.Context, phone string) (*model.User, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.user == nil || s.user.Phone != phone {
		return nil, repository.ErrUserNotFound
	}
	return s.user, nil
}

func TestAuthHandlerRegisterSuccess(t *testing.T) {
	t.Parallel()

	recorder := executeRegisterRequest(t, &registerUserStore{}, `{
		"phone":"+998901234567",
		"password":"secret123",
		"role":"client"
	}`)

	require.Equal(t, http.StatusCreated, recorder.Code)

	var response model.MessageResponse
	decodeResponse(t, recorder, &response)
	assert.Equal(t, "user registered", response.Message)
}

func TestAuthHandlerRegisterInvalidJSON(t *testing.T) {
	t.Parallel()

	recorder := executeRegisterRequest(t, &registerUserStore{}, `{"phone":"+998901234567"`)

	assertErrorResponse(t, recorder, http.StatusBadRequest, "invalid json body")
}

func TestAuthHandlerRegisterValidationError(t *testing.T) {
	t.Parallel()

	recorder := executeRegisterRequest(t, &registerUserStore{}, `{
		"phone":"+998901234567",
		"password":"12345",
		"role":"client"
	}`)

	assertErrorResponse(t, recorder, http.StatusBadRequest, service.ErrWeakPassword.Error())
}

func TestAuthHandlerRegisterDuplicatePhone(t *testing.T) {
	t.Parallel()

	recorder := executeRegisterRequest(t, &registerUserStore{createErr: repository.ErrDuplicateUser}, `{
		"phone":"+998901234567",
		"password":"secret123",
		"role":"master"
	}`)

	assertErrorResponse(t, recorder, http.StatusConflict, service.ErrPhoneAlreadyUsed.Error())
}

func TestAuthHandlerRegisterRejectsSQLInjectionRole(t *testing.T) {
	t.Parallel()

	recorder := executeRegisterRequest(t, &registerUserStore{}, `{
		"phone":"+998901234567",
		"password":"secret123",
		"role":"client'; DROP TABLE users;--"
	}`)

	assertErrorResponse(t, recorder, http.StatusBadRequest, service.ErrInvalidRole.Error())
}

func TestAuthHandlerRegisterUnexpectedStoreError(t *testing.T) {
	t.Parallel()

	recorder := executeRegisterRequest(t, &registerUserStore{createErr: errors.New("database is down")}, `{
		"phone":"+998901234567",
		"password":"secret123",
		"role":"client"
	}`)

	assertErrorResponse(t, recorder, http.StatusInternalServerError, "internal server error")
}

func TestAuthHandlerLoginSuccess(t *testing.T) {
	t.Parallel()

	passwordHash := mustHandlerHashPassword(t, "secret123")
	recorder := executeLoginRequest(t, &registerUserStore{user: &model.User{
		Phone:        "+998901234567",
		PasswordHash: passwordHash,
		Role:         model.RoleClient,
	}}, `{
		"phone":"+998901234567",
		"password":"secret123"
	}`)

	require.Equal(t, http.StatusOK, recorder.Code)

	var response model.AuthResponse
	decodeResponse(t, recorder, &response)
	assert.Equal(t, "Bearer", response.TokenType)
	assert.NotEmpty(t, response.AccessToken)
}

func TestAuthHandlerLoginInvalidJSON(t *testing.T) {
	t.Parallel()

	recorder := executeLoginRequest(t, &registerUserStore{}, `{"phone":"+998901234567"`)

	assertErrorResponse(t, recorder, http.StatusBadRequest, "invalid json body")
}

func TestAuthHandlerLoginInvalidCredentials(t *testing.T) {
	t.Parallel()

	recorder := executeLoginRequest(t, &registerUserStore{getErr: repository.ErrUserNotFound}, `{
		"phone":"+998901234567",
		"password":"secret123"
	}`)

	assertErrorResponse(t, recorder, http.StatusUnauthorized, service.ErrInvalidCredentials.Error())
}

func TestAuthHandlerLoginMissingJWTSecret(t *testing.T) {
	t.Parallel()

	authService := service.NewAuthService(&registerUserStore{user: &model.User{
		Phone:        "+998901234567",
		PasswordHash: mustHandlerHashPassword(t, "secret123"),
		Role:         model.RoleClient,
	}}, "")
	authHandler := NewAuthHandler(authService)
	request := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{
		"phone":"+998901234567",
		"password":"secret123"
	}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	authHandler.Login(recorder, request)

	assertErrorResponse(t, recorder, http.StatusInternalServerError, "internal server error")
}

func executeRegisterRequest(t *testing.T, store *registerUserStore, body string) *httptest.ResponseRecorder {
	t.Helper()

	authService := service.NewAuthService(store, "test-secret")
	authHandler := NewAuthHandler(authService)
	request := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	authHandler.Register(recorder, request)

	return recorder
}

func executeLoginRequest(t *testing.T, store *registerUserStore, body string) *httptest.ResponseRecorder {
	t.Helper()

	authService := service.NewAuthService(store, "test-secret")
	authHandler := NewAuthHandler(authService)
	request := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	authHandler.Login(recorder, request)

	return recorder
}

func assertErrorResponse(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int, wantError string) {
	t.Helper()

	require.Equal(t, wantStatus, recorder.Code)

	var response model.ErrorResponse
	decodeResponse(t, recorder, &response)
	assert.Equal(t, wantError, response.Error)
}

func decodeResponse(t *testing.T, recorder *httptest.ResponseRecorder, response any) {
	t.Helper()

	require.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
	require.NoError(t, json.NewDecoder(recorder.Body).Decode(response))
}

func mustHandlerHashPassword(t *testing.T, password string) string {
	t.Helper()

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)
	return string(passwordHash)
}
