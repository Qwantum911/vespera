package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
)

var (
	ErrInvalidRole        = errors.New("role must be client or master")
	ErrInvalidCredentials = errors.New("invalid phone or password")
	ErrPhoneAlreadyUsed   = errors.New("phone already registered")
	ErrWeakPassword       = errors.New("password must be at least 6 characters")
	ErrJWTSecretMissing   = errors.New("jwt secret is missing")
)

type UserStore interface {
	CreateUser(ctx context.Context, user *model.User) error
	GetUserByPhone(ctx context.Context, phone string) (*model.User, error)
}

type AuthService struct {
	users     UserStore
	jwtSecret string
	tokenTTL  time.Duration
}

func NewAuthService(users UserStore, jwtSecret string) *AuthService {
	return &AuthService{
		users:     users,
		jwtSecret: jwtSecret,
		tokenTTL:  24 * time.Hour,
	}
}

func (s *AuthService) Register(ctx context.Context, req model.RegisterRequest) error {
	phone := strings.TrimSpace(req.Phone)
	role := strings.TrimSpace(req.Role)

	if phone == "" || req.Password == "" {
		return ErrInvalidCredentials
	}

	if len(req.Password) < 6 {
		return ErrWeakPassword
	}

	if !model.IsValidRole(role) {
		return ErrInvalidRole
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	user := &model.User{
		ID:           uuid.New(),
		Phone:        phone,
		PasswordHash: string(passwordHash),
		Role:         role,
	}

	if err := s.users.CreateUser(ctx, user); err != nil {
		if errors.Is(err, repository.ErrDuplicateUser) {
			return ErrPhoneAlreadyUsed
		}

		return err
	}

	return nil
}

func (s *AuthService) Login(ctx context.Context, req model.LoginRequest) (*model.AuthResponse, error) {
	phone := strings.TrimSpace(req.Phone)
	if phone == "" || req.Password == "" {
		return nil, ErrInvalidCredentials
	}

	user, err := s.users.GetUserByPhone(ctx, phone)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}

		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := s.buildAccessToken(user)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
	}, nil
}

func (s *AuthService) buildAccessToken(user *model.User) (string, error) {
	if s.jwtSecret == "" {
		return "", ErrJWTSecretMissing
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   user.ID.String(),
		"phone": user.Phone,
		"role":  user.Role,
		"iat":   now.Unix(),
		"exp":   now.Add(s.tokenTTL).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}
