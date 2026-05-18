package middlewares

import (
	"attendance-system-backend/internal/config"
	"attendance-system-backend/internal/repository"
	"attendance-system-backend/internal/utils"
	"context"
	"net/http"
	"strings"
	"time"
)

type contextKey string

const UserContextKey contextKey = "user"

func AuthMiddleware(cfg *config.Config, sessionRepo repository.SessionRepository) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "missing authorization header", http.StatusUnauthorized)
				return
			}
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "invalid authorization header format", http.StatusUnauthorized)
				return
			}
			tokenString := parts[1]
			claims, err := utils.ParseJWT(tokenString, cfg.JWTSecret)
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			// Проверяем, что сессия активна в БД
			tokenHash := utils.HashToken(tokenString)
			session, err := sessionRepo.GetByTokenHash(r.Context(), tokenHash)
			if err != nil || !session.Active || session.ExpiresAt.Before(time.Now()) {
				http.Error(w, "session expired or invalid", http.StatusUnauthorized)
				return
			}
			// Можно также проверить fingerprint из заголовка X-Fingerprint, если нужно
			ctx := context.WithValue(r.Context(), UserContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserClaims(ctx context.Context) (*utils.Claims, bool) {
	claims, ok := ctx.Value(UserContextKey).(*utils.Claims)
	return claims, ok
}
