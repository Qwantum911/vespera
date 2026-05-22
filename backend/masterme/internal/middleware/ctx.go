package middleware

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

type contextKey string

const (
	userIDKey contextKey = "user_id"
	roleKey   contextKey = "role"
	phoneKey  contextKey = "phone"
)

var (
	ErrUserIDNotFound = errors.New("user_id not found in context")
	ErrRoleNotFound   = errors.New("role not found in context")
)

func contextWithUser(ctx context.Context, userID uuid.UUID, role, phone string) context.Context {
	ctx = context.WithValue(ctx, userIDKey, userID)
	ctx = context.WithValue(ctx, roleKey, role)
	return context.WithValue(ctx, phoneKey, phone)
}

// WithTestUser injects JWT user markers into ctx the same way as Auth middleware.
// Intended for HTTP handler tests that invoke handlers without middleware.
func WithTestUser(ctx context.Context, userID uuid.UUID, role string) context.Context {
	return contextWithUser(ctx, userID, role, "")
}

func UserIDFromCtx(ctx context.Context) (uuid.UUID, error) {
	userID, ok := ctx.Value(userIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, ErrUserIDNotFound
	}

	return userID, nil
}

func RoleFromCtx(ctx context.Context) (string, error) {
	role, ok := ctx.Value(roleKey).(string)
	if !ok || role == "" {
		return "", ErrRoleNotFound
	}

	return role, nil
}

func PhoneFromCtx(ctx context.Context) string {
	phone, _ := ctx.Value(phoneKey).(string)
	return phone
}
