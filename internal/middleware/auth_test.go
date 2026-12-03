package middleware

import (
	"context"
	"errors"
	"github.com/34codezak/makeworkflow/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

type mockAuthService struct {
	userID uuid.UUID
	err    error
}

func (m *mockAuthService) ValidateToken(
	ctx context.Context,
	token string,
) (uuid.UUID, error) {
	return m.userID, m.err
}

func (m *mockAuthService) Register(
	ctx context.Context,
	email, password, name string,
) (*models.User, error) {
	return nil, nil
}

func (m *mockAuthService) Login(
	ctx context.Context,
	email, password string,
) (string, error) {
	return "", nil
}

func TestAuthMiddleware(t *testing.T) {
	userID := uuid.New()

	tests := []struct {
		name       string
		header     string
		serviceErr error
		wantStatus int
	}{
		{
			name:       "Valid token",
			header:     "Bearer valid-token",
			wantStatus: http.StatusOK,
		},
		{
			name:       "Missing header",
			header:     "",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "Invalid scheme",
			header:     "Basic token",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "Missing token",
			header:     "Bearer",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "Invalid token",
			header:     "Bearer invalid-token",
			serviceErr: errors.New("invalid token"),
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authSvc := &mockAuthService{
				userID: userID,
				err:    tt.serviceErr,
			}

			handler := Auth(authSvc)(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					id, ok := UserIDFromContext(r.Context())

					if !ok || id != userID {
						t.Error("authenticated user ID missing from context")
					}

					w.WriteHeader(http.StatusOK)
				}),
			)

			req := httptest.NewRequest(
				http.MethodGet,
				"/protected",
				nil,
			)

			req.Header.Set("Authorization", tt.header)

			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf(
					"expected status %d, got %d",
					tt.wantStatus,
					rec.Code,
				)
			}
		})
	}
}
