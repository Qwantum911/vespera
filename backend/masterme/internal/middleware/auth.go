package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type jwtClaims struct {
	Role  string `json:"role"`
	Phone string `json:"phone"`
	jwt.RegisteredClaims
}

func Auth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, role, phone, err := parseBearerToken(r.Header.Get("Authorization"), jwtSecret)
			if err != nil {
				writeUnauthorized(w)
				return
			}

			ctx := contextWithUser(r.Context(), userID, role, phone)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func parseBearerToken(header string, jwtSecret string) (uuid.UUID, string, string, error) {
	if jwtSecret == "" {
		return uuid.Nil, "", "", errors.New("jwt secret is empty")
	}

	tokenString, ok := strings.CutPrefix(header, "Bearer ")
	tokenString = strings.TrimSpace(tokenString)
	if !ok || tokenString == "" {
		return uuid.Nil, "", "", errors.New("authorization bearer token is missing")
	}

	claims := &jwtClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected jwt signing method")
		}
		return []byte(jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return uuid.Nil, "", "", errors.New("invalid jwt token")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, "", "", errors.New("invalid user id in token")
	}

	if claims.Role == "" {
		return uuid.Nil, "", "", errors.New("role is missing in token")
	}

	return userID, claims.Role, claims.Phone, nil
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": "unauthorized",
	})
}
