package handlers

import (
	"bytes"
	"encoding/json"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/34codezak/makeworkflow/internal/services"
)

func TestAuthHandler_Register(t *testing.T) {
	mockSvc := &mockAuthService{
		RegisterFunc: func(ctx context.Context, email, password, name string) (*models.User, error) {
			if email == "exists@test.com" {
				return nil, services.ErrUserExists
			}
			return &models.User{Email: email, Name: name}, nil
		},
	}
	h := NewAuthHandler(mockSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/register", h.Register)

	tests := []struct {
		name           string
		body           interface{}
		expectedStatus int
	}{
		{"Success", registerRequest{Email: "new@test.com", Password: "pass", Name: "New"}, http.StatusCreated},
		{"User Exists", registerRequest{Email: "exists@test.com", Password: "pass", Name: "Exists"}, http.StatusConflict},
		{"Missing Email", registerRequest{Password: "pass"}, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var bodyBytes []byte
			if b, ok := tt.body.([]byte); ok {
				bodyBytes = b
			} else {
				bodyBytes, _ = json.Marshal(tt.body)
			}

			req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			mux.ServeHTTP(rr, req)

			if tt.name == "Success" && rr.Code != http.StatusCreated {
				t.Errorf("expected status 201, got %d", rr.Code)
			}
			if tt.name == "User Exists" && rr.Code != http.StatusConflict {
				t.Errorf("expected status 409, got %d", rr.Code)
			}
			if tt.name == "Missing Email" && rr.Code != http.StatusBadRequest {
				t.Errorf("expected status 400, got %d", rr.Code)
			}
		})
	}
}

func TestAuthHandler_Login(t *testing.T) {
	mockSvc := &mockAuthService{
		LoginFunc: func(ctx context.Context, email, password string) (string, error) {
			if email == "bad@test.com" {
				return "", services.ErrInvalidCredentials
			}
			return "mock-jwt-token", nil
		},
	}
	h := NewAuthHandler(mockSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/login", h.Login)

	req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader([]byte(`{"email":"good@test.com","password":"pass"}`)))
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
	
	var resp map[string]string
	json.NewDecoder(rr.Body).Decode(&resp)
	if resp["token"] != "mock-jwt-token" {
		t.Errorf("expected token mock-jwt-token, got %s", resp["token"])
	}
}

