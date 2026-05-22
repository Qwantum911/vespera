package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
)

type fakeUserStore struct {
	createErr   error
	getErr      error
	createdUser *model.User
	foundUser   *model.User
	createCalls int
	getCalls    int
}

func (s *fakeUserStore) CreateUser(_ context.Context, user *model.User) error {
	s.createCalls++
	s.createdUser = user
	return s.createErr
}

func (s *fakeUserStore) GetUserByPhone(_ context.Context, phone string) (*model.User, error) {
	s.getCalls++
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.foundUser == nil || s.foundUser.Phone != phone {
		return nil, repository.ErrUserNotFound
	}
	return s.foundUser, nil
}

func TestAuthServiceRegisterSuccess(t *testing.T) {
	t.Parallel()

	// Arrange
	store := &fakeUserStore{}
	svc := NewAuthService(store, "test-secret")

	request := registerRequestFromJSON[model.RegisterRequest](t, `{
		"phone":" +998901234567 ",
		"password":"secret123",
		"role":" client "
	}`)

	// Act
	err := svc.Register(context.Background(), request)

	// Assert
	require.NoError(t, err)
	require.Equal(t, 1, store.createCalls)
	require.NotNil(t, store.createdUser)
	assert.Equal(t, "+998901234567", store.createdUser.Phone)
	assert.Equal(t, model.RoleClient, store.createdUser.Role)
	assert.NotEqual(t, "secret123", store.createdUser.PasswordHash)
	require.NoError(t, bcrypt.CompareHashAndPassword([]byte(store.createdUser.PasswordHash), []byte("secret123")))
	assert.NotEqual(t, uuid.Nil, store.createdUser.ID)
}

func TestAuthServiceRegisterValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		requestJSON string
		wantErr     error
	}{
		{
			name: "empty phone",
			requestJSON: `{
				"phone":" ",
				"password":"secret123",
				"role":"client"
			}`,
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "weak password",
			requestJSON: `{
				"phone":"+998901234567",
				"password":"12345",
				"role":"client"
			}`,
			wantErr: ErrWeakPassword,
		},
		{
			name: "invalid role",
			requestJSON: `{
				"phone":"+998901234567",
				"password":"secret123",
				"role":"admin"
			}`,
			wantErr: ErrInvalidRole,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			store := &fakeUserStore{}
			svc := NewAuthService(store, "test-secret")
			request := registerRequestFromJSON[model.RegisterRequest](t, tt.requestJSON)

			// Act
			err := svc.Register(context.Background(), request)

			// Assert
			require.ErrorIs(t, err, tt.wantErr)
			assert.Zero(t, store.createCalls)
		})
	}
}

func TestAuthServiceRegisterDuplicatePhone(t *testing.T) {
	t.Parallel()

	// Arrange
	store := &fakeUserStore{createErr: repository.ErrDuplicateUser}
	svc := NewAuthService(store, "test-secret")

	request := registerRequestFromJSON[model.RegisterRequest](t, `{
		"phone":"+998901234567",
		"password":"secret123",
		"role":"master"
	}`)

	// Act
	err := svc.Register(context.Background(), request)

	// Assert
	require.ErrorIs(t, err, ErrPhoneAlreadyUsed)
	assert.Equal(t, 1, store.createCalls)
}

func TestAuthServiceRegisterRejectsSQLInjectionRoleFromJSON(t *testing.T) {
	t.Parallel()

	// Arrange
	store := &fakeUserStore{}
	svc := NewAuthService(store, "test-secret")

	request := registerRequestFromJSON[model.RegisterRequest](t, `{
		"phone":"+998901234567",
		"password":"secret123",
		"role":"client'; DROP TABLE users;--"
	}`)

	// Act
	err := svc.Register(context.Background(), request)

	// Assert
	require.ErrorIs(t, err, ErrInvalidRole)
	assert.Zero(t, store.createCalls)
}

func TestAuthServiceLoginSuccessBuildsJWT(t *testing.T) {
	t.Parallel()

	// Arrange
	passwordHash := mustHashPassword(t, "secret123")
	userID := uuid.New()
	store := &fakeUserStore{
		foundUser: &model.User{
			ID:           userID,
			Phone:        "+998901234567",
			PasswordHash: passwordHash,
			Role:         model.RoleClient,
		},
	}
	svc := NewAuthService(store, "test-secret")
	request := registerRequestFromJSON[model.LoginRequest](t, `{
		"phone":" +998901234567 ",
		"password":"secret123"
	}`)

	// Act
	response, err := svc.Login(context.Background(), request)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, response)
	assert.Equal(t, "Bearer", response.TokenType)
	assert.NotEmpty(t, response.AccessToken)
	assert.Equal(t, 1, store.getCalls)

	parsed, err := jwt.Parse(response.AccessToken, func(token *jwt.Token) (any, error) {
		require.Equal(t, jwt.SigningMethodHS256, token.Method)
		return []byte("test-secret"), nil
	})
	require.NoError(t, err)
	require.True(t, parsed.Valid)

	claims, ok := parsed.Claims.(jwt.MapClaims)
	require.True(t, ok)
	assert.Equal(t, userID.String(), claims["sub"])
	assert.Equal(t, "+998901234567", claims["phone"])
	assert.Equal(t, model.RoleClient, claims["role"])
}

func TestAuthServiceLoginErrors(t *testing.T) {
	t.Parallel()

	validHash := mustHashPassword(t, "secret123")
	tests := []struct {
		name        string
		requestJSON string
		store       *fakeUserStore
		secret      string
		wantErr     error
	}{
		{
			name: "empty phone",
			requestJSON: `{
				"phone":" ",
				"password":"secret123"
			}`,
			store:   &fakeUserStore{},
			secret:  "test-secret",
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "empty password",
			requestJSON: `{
				"phone":"+998901234567",
				"password":""
			}`,
			store:   &fakeUserStore{},
			secret:  "test-secret",
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "user not found",
			requestJSON: `{
				"phone":"+998901234567",
				"password":"secret123"
			}`,
			store:   &fakeUserStore{getErr: repository.ErrUserNotFound},
			secret:  "test-secret",
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "wrong password",
			requestJSON: `{
				"phone":"+998901234567",
				"password":"wrong-password"
			}`,
			store: &fakeUserStore{foundUser: &model.User{
				ID:           uuid.New(),
				Phone:        "+998901234567",
				PasswordHash: validHash,
				Role:         model.RoleClient,
			}},
			secret:  "test-secret",
			wantErr: ErrInvalidCredentials,
		},
		{
			name: "missing JWT secret",
			requestJSON: `{
				"phone":"+998901234567",
				"password":"secret123"
			}`,
			store: &fakeUserStore{foundUser: &model.User{
				ID:           uuid.New(),
				Phone:        "+998901234567",
				PasswordHash: validHash,
				Role:         model.RoleMaster,
			}},
			secret:  "",
			wantErr: ErrJWTSecretMissing,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			svc := NewAuthService(tt.store, tt.secret)
			request := registerRequestFromJSON[model.LoginRequest](t, tt.requestJSON)

			// Act
			response, err := svc.Login(context.Background(), request)

			// Assert
			require.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, response)
		})
	}
}

func registerRequestFromJSON[T any](t *testing.T, raw string) T {
	t.Helper()

	var request T
	if err := json.Unmarshal([]byte(raw), &request); err != nil {
		t.Fatalf("decode request JSON: %v", err)
	}

	return request
}

func mustHashPassword(t *testing.T, password string) string {
	t.Helper()

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)
	return string(passwordHash)
}
