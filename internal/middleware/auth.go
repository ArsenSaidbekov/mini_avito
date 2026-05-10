package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userIDKey contextKey = "userID"

var (
	ErrMissingAuthHeader = errors.New("missing Authorization header")
	ErrInvalidAuthFormat = errors.New("invalid Authorization header format")
	ErrInvalidToken      = errors.New("invalid or expired token")
	ErrNoUserIDInToken   = errors.New("token does not contain user_id")
)

func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	secret := []byte(jwtSecret)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			//  Достаём заголовок Authorization.
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, ErrMissingAuthHeader.Error(), http.StatusUnauthorized)
				return
			}

			// Заголовок должен быть в формате "Bearer <token>".
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
				http.Error(w, ErrInvalidAuthFormat.Error(), http.StatusUnauthorized)
				return
			}
			tokenString := parts[1]

			// Парсим и валидируем токен.
			token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return secret, nil
			})
			if err != nil || !token.Valid {
				http.Error(w, ErrInvalidToken.Error(), http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, ErrInvalidToken.Error(), http.StatusUnauthorized)
				return
			}

			userIDFloat, ok := claims["user_id"].(float64)
			if !ok {
				http.Error(w, ErrNoUserIDInToken.Error(), http.StatusUnauthorized)
				return
			}
			userID := int(userIDFloat)
			if userID <= 0 {
				http.Error(w, ErrNoUserIDInToken.Error(), http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) (int, bool) {
	userID, ok := ctx.Value(userIDKey).(int)
	if !ok || userID <= 0 {
		return 0, false
	}
	return userID, true
}
