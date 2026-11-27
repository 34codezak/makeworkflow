/*
validates the token or session on protected routes 
	and puts the user into the request context.
*/

package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/34codezak/makeworkflow/internal/services"
)

type ctxKey string

const userIDKey ctxKey = "userID"

func Auth(authService services.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				authHeader := r.Header.Get("Authorization")

				if authHeader == "" {
					http.Error(w, `{"error": "missing authorization header"}`, http.StatusUnauthorized)
					return
				}

				token := strings.TrimPrefix(authHeader, "Bearer ")

				if token == authHeader {
					http.Error(w, `{"error": "invalid authorization format"}`, http.StatusUnauthorized)
					return
				}

				userID, err := authService.ValidateToken(r.Context(), token)

				if err != nil {
					http.Error(w, `{"error": "invalid or expired token"}`, http.StatusUnauthorized)
					return
				}

				ctx := context.WithValue(r.Context(), userIDKey, userID)
				next.ServeHTTP(w, r.WithContext(ctx))
			})
	}
}

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	return id, ok
}

