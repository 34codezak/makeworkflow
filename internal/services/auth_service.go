package services

import (
	"context"
	"errors"
	"time"
	"fmt"

	"github.com/34codezak/makeworkflow/internal/config"
	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/34codezak/makeworkflow/internal/repositories"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// sentinel error pattern:
/*
	defines two package-level error values
	It creates a single, shared error value.
	Callers can then check for it with errors.Is
*/
var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserExists         = errors.New("user already exists")
)

// Contract — callers depend on this, not the concrete type
type AuthService interface {
	Register(ctx context.Context, email, password, name string) (*models.User, error)

	Login(ctx context.Context, email, password string) (string, error)

	ValidateToken(ctx context.Context, token string) (uuid.UUID, error)
}

// Implementation holding a UserRepository and *config.Config
type authService struct {
	userRepo repositories.UserRepository

	cfg *config.Config
}

// Constructor (factory) — returns the interface, enabling test mocks
func NewAuthService(repo repositories.UserRepository, cfg *config.Config) AuthService {
	return &authService{userRepo: repo, cfg: cfg}
}

func (s *authService) Register(ctx context.Context, email, password, name string) (*models.User, error) {
	// Check if exists
	_, err := s.userRepo.GetByEmail(ctx, email)

	// If duplicate
	if err == nil {
		return nil, ErrUserExists
	}
	// If DB error - propagated
	if !errors.Is(err, repositories.ErrUserNotFound) {
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{Email: email, Password: string(hashed), Name: name}

	// Persist
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)

	if err != nil {
		return "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return s.generateToken(user.ID)
}

func (s *authService) ValidateToken(
    ctx context.Context,
    tokenString string,
) (uuid.UUID, error) {

    if err := ctx.Err(); err != nil {
        return uuid.Nil, err
    }

    claims := &jwt.RegisteredClaims{}

    token, err := jwt.ParseWithClaims(
        tokenString,
        claims,
        func(token *jwt.Token) (interface{}, error) {
            if token.Method != jwt.SigningMethodHS256 {
                return nil, errors.New("unexpected signing method")
            }

            return []byte(s.cfg.JWTSecret), nil
        },
        jwt.WithValidMethods([]string{
            jwt.SigningMethodHS256.Alg(),
        }),
        jwt.WithExpirationRequired(),
        jwt.WithIssuedAt(),
    )

    if err != nil {
        return uuid.Nil, fmt.Errorf("validate token: %w", err)
    }

    if !token.Valid {
        return uuid.Nil, errors.New("invalid token")
    }

    userID, err := uuid.Parse(claims.Subject)
    if err != nil || userID == uuid.Nil {
        return uuid.Nil, errors.New("invalid token subject")
    }

    return userID, nil
}

// On success, this function mints a JWT and returns it
func (s *authService) generateToken(userID uuid.UUID) (string, error) {
	claims := &jwt.RegisteredClaims{
		Subject:   userID.String(),
		Issuer:    s.cfg.JWTIssuer,                     // makeworkflow-api
		Audience:  jwt.ClaimStrings{s.cfg.JWTAudience}, // makeworkflow-client
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(s.cfg.JWTExpiry) * time.Hour)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}

/*
	There's a race condition between the check and the insert.
	A unique constraint on the email column in the DB is the real guard;
		the in-code check is just fast-fail UX.
*/

// Training Day 7 //
