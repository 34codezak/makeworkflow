package services

import (
	"context"
	"errors"
	"testing"

	"github.com/34codezak/makeworkflow/internal/config"
	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/34codezak/makeworkflow/internal/repositories"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func TestAuthService_Register(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{JWTSecret: "test-secret", JWTExpiry: 1}

	t.Run("Success", func(t *testing.T) {
		repo := &mockUserRepo{
			GetByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, repositories.ErrUserNotFound
			},
			CreateFunc: func(ctx context.Context, u *models.User) error { return nil },
		}
		svc := NewAuthService(repo, cfg)
		user, err := svc.Register(ctx, "test@test.com", "password", "Test")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if user.Email != "test@test.com" {
			t.Errorf("expected email test@test.com, got %s", user.Email)
		}
	})

	t.Run("User Exists", func(t *testing.T) {
		repo := &mockUserRepo{
			GetByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &models.User{}, nil
			},
		}
		svc := NewAuthService(repo, cfg)
		_, err := svc.Register(ctx, "test@test.com", "password", "Test")
		if !errors.Is(err, ErrUserExists) {
			t.Errorf("expected ErrUserExists, got %v", err)
		}
	})
}

func TestAuthService_Login(t *testing.T) {
	ctx := context.Background()
	cfg := &config.Config{JWTSecret: "test-secret", JWTExpiry: 1}
	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)

	t.Run("Success", func(t *testing.T) {
		repo := &mockUserRepo{
			GetByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &models.User{ID: uuid.New(), Email: email, Password: string(hash)}, nil
			},
		}
		svc := NewAuthService(repo, cfg)
		token, err := svc.Login(ctx, "test@test.com", "password")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if token == "" {
			t.Error("expected token, got empty string")
		}
	})

	t.Run("Invalid Password", func(t *testing.T) {
		repo := &mockUserRepo{
			GetByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &models.User{ID: uuid.New(), Email: email, Password: string(hash)}, nil
			},
		}
		svc := NewAuthService(repo, cfg)
		_, err := svc.Login(ctx, "test@test.com", "wrongpassword")
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("expected ErrInvalidCredentials, got %v", err)
		}
	})
}
