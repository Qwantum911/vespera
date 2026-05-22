package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Qwantum911/masterme/internal/handler"
	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
	"github.com/Qwantum911/masterme/internal/service"
)

type e2eUserStore struct {
	mu    sync.Mutex
	users map[string]*model.User
}

func newE2EUserStore() *e2eUserStore {
	return &e2eUserStore{users: make(map[string]*model.User)}
}

func (s *e2eUserStore) CreateUser(_ context.Context, user *model.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[user.Phone]; ok {
		return repository.ErrDuplicateUser
	}

	copied := *user
	s.users[user.Phone] = &copied
	return nil
}

func (s *e2eUserStore) GetUserByPhone(_ context.Context, phone string) (*model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.users[phone]
	if !ok {
		return nil, repository.ErrUserNotFound
	}

	copied := *user
	return &copied, nil
}

func TestAuthE2ERegisterLoginAndAccessProtectedEndpoint(t *testing.T) {
	t.Parallel()

	server := newAuthTestServer()
	defer server.Close()

	registerResponse := postJSON(t, server.URL+"/api/v1/auth/register", `{
		"phone":"+998901234567",
		"password":"secret123",
		"role":"client"
	}`)
	defer registerResponse.Body.Close()
	assertJSONMessage(t, registerResponse, http.StatusCreated, "user registered")

	loginResponse := postJSON(t, server.URL+"/api/v1/auth/login", `{
		"phone":"+998901234567",
		"password":"secret123"
	}`)
	defer loginResponse.Body.Close()
	require.Equal(t, http.StatusOK, loginResponse.StatusCode)

	var authResponse model.AuthResponse
	decodeJSONResponse(t, loginResponse, &authResponse)
	require.Equal(t, "Bearer", authResponse.TokenType)
	require.NotEmpty(t, authResponse.AccessToken)

	protectedRequest, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/protected/profile", nil)
	require.NoError(t, err)
	protectedRequest.Header.Set("Authorization", "Bearer "+authResponse.AccessToken)

	protectedResponse, err := http.DefaultClient.Do(protectedRequest)
	require.NoError(t, err)
	defer protectedResponse.Body.Close()
	assertJSONMessage(t, protectedResponse, http.StatusOK, "protected access granted")
}

func TestRegistrationE2ESuccessAndDuplicatePhone(t *testing.T) {
	t.Parallel()

	server := newAuthTestServer()
	defer server.Close()

	body := `{
		"phone":"+998901234568",
		"password":"secret123",
		"role":"client"
	}`

	firstResponse := postJSON(t, server.URL+"/api/v1/auth/register", body)
	defer firstResponse.Body.Close()
	assertJSONMessage(t, firstResponse, http.StatusCreated, "user registered")

	secondResponse := postJSON(t, server.URL+"/api/v1/auth/register", body)
	defer secondResponse.Body.Close()
	assertJSONError(t, secondResponse, http.StatusConflict, service.ErrPhoneAlreadyUsed.Error())
}

func TestRegistrationE2ERejectsSQLInjectionRole(t *testing.T) {
	t.Parallel()

	server := newAuthTestServer()
	defer server.Close()

	response := postJSON(t, server.URL+"/api/v1/auth/register", `{
		"phone":"+998901234569",
		"password":"secret123",
		"role":"client'; DROP TABLE users;--"
	}`)
	defer response.Body.Close()

	assertJSONError(t, response, http.StatusBadRequest, service.ErrInvalidRole.Error())
}

func TestRegistrationE2EHandlesSQLInjectionPhoneAsData(t *testing.T) {
	t.Parallel()

	server := newAuthTestServer()
	defer server.Close()

	response := postJSON(t, server.URL+"/api/v1/auth/register", `{
		"phone":"+998901234570'; DROP TABLE users;--",
		"password":"secret123",
		"role":"client"
	}`)
	defer response.Body.Close()

	assertJSONMessage(t, response, http.StatusCreated, "user registered")
}

func TestProtectedE2ERejectsMissingToken(t *testing.T) {
	t.Parallel()

	server := newAuthTestServer()
	defer server.Close()

	response, err := http.Get(server.URL + "/api/v1/protected/profile")
	require.NoError(t, err)
	defer response.Body.Close()

	assertJSONError(t, response, http.StatusUnauthorized, "missing bearer token")
}

func newAuthTestServer() *httptest.Server {
	const jwtSecret = "test-secret"

	store := newE2EUserStore()
	authService := service.NewAuthService(store, jwtSecret)
	authHandler := handler.NewAuthHandler(authService)

	router := chi.NewRouter()
	router.Route("/api/v1", func(r chi.Router) {
		authHandler.RegisterRoutes(r)
		r.With(requireJWT(jwtSecret)).Get("/protected/profile", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(model.MessageResponse{Message: "protected access granted"})
		})
	})

	return httptest.NewServer(router)
}

func requireJWT(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenValue := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if tokenValue == "" || tokenValue == r.Header.Get("Authorization") {
				writeE2EError(w, http.StatusUnauthorized, "missing bearer token")
				return
			}

			token, err := jwt.Parse(tokenValue, func(token *jwt.Token) (any, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(secret), nil
			})
			if err != nil || !token.Valid {
				writeE2EError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func postJSON(t *testing.T, url string, body string) *http.Response {
	t.Helper()

	response, err := http.Post(url, "application/json", bytes.NewBufferString(body))
	require.NoError(t, err)
	return response
}

func assertJSONMessage(t *testing.T, response *http.Response, wantStatus int, wantMessage string) {
	t.Helper()

	require.Equal(t, wantStatus, response.StatusCode)

	var payload model.MessageResponse
	decodeJSONResponse(t, response, &payload)
	assert.Equal(t, wantMessage, payload.Message)
}

func assertJSONError(t *testing.T, response *http.Response, wantStatus int, wantError string) {
	t.Helper()

	require.Equal(t, wantStatus, response.StatusCode)

	var payload model.ErrorResponse
	decodeJSONResponse(t, response, &payload)
	assert.Equal(t, wantError, payload.Error)
}

func decodeJSONResponse(t *testing.T, response *http.Response, payload any) {
	t.Helper()

	require.Equal(t, "application/json", response.Header.Get("Content-Type"))
	err := json.NewDecoder(response.Body).Decode(payload)
	if errors.Is(err, http.ErrBodyReadAfterClose) {
		t.Fatal("response body was closed before JSON decoding")
	}
	require.NoError(t, err)
}

func writeE2EError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(model.ErrorResponse{Error: message})
}
