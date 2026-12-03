/*
validates the token or session on protected routes
	and puts the user into the request context.
*/

package middleware

import (
    "context"
    "encoding/json"
    "net/http"
    "strings"

    "github.com/34codezak/makeworkflow/internal/services"
    "github.com/google/uuid"
)

type ctxKey string

const userIDKey ctxKey = "userID"

func Auth(authService services.AuthService) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

            authHeader := r.Header.Get("Authorization")

            parts := strings.Fields(authHeader)

            if len(parts) != 2 ||
                !strings.EqualFold(parts[0], "Bearer") {
                writeAuthError(w, http.StatusUnauthorized,
                    "invalid authorization header")
                return
            }

            token := parts[1]

            userID, err := authService.ValidateToken(
                r.Context(),
                token,
            )

            if err != nil {
                writeAuthError(w, http.StatusUnauthorized,
                    "invalid or expired token")
                return
            }

            ctx := context.WithValue(
                r.Context(),
                userIDKey,
                userID,
            )

            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
    id, ok := ctx.Value(userIDKey).(uuid.UUID)
    return id, ok
}

func writeAuthError(
    w http.ResponseWriter,
    status int,
    message string,
) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)

    _ = json.NewEncoder(w).Encode(map[string]string{
        "error": message,
    })
}
