// Unit test for the config package

package config

import (
	"os"
	"testing"
)

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		envValue string
		fallback string
		expected string
	}{
		{
			name:     "returns environment variavle when set",
			key:      "TEST_ENV_STRING",
			envValue: "custom_value",
			fallback: "fallback_value",
			expected: "custom_value",
		},
		{
			name:     "returns fallback when environment variable is not set",
			key:      "TEST_ENV_STRING_MISSING",
			envValue: "",
			fallback: "fallback_value",
			expected: "fallback_value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue == "" {
				os.Unsetenv(tt.key)
			} else {
				t.Setenv(tt.key, tt.envValue)
			}

			result := getEnv(tt.key, tt.fallback)
			if result != tt.expected {
				t.Errorf("getEnv() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestGetEnvInt(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		envValue string
		fallback int
		expected int
	}{
		{
			name:     "returns integer when environment variable is a valid number",
			key:      "TEST_ENV_INT",
			envValue: "42",
			fallback: 10,
			expected: 42,
		},
		{
			name:     "returns fallback when environment variable is not set",
			key:      "TEST_ENV_INT_MISSING",
			envValue: "",
			fallback: 99,
			expected: 99,
		},
		{
			name:     "returns fallback when environment variable is NOT a valid integer",
			key:      "TEST_ENV_INT_INVALID",
			envValue: "not_a_number",
			fallback: 88,
			expected: 88,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue == "" {
				os.Unsetenv(tt.key)
			} else {
				t.Setenv(tt.key, tt.envValue)
			}

			result := getEnvInt(tt.key, tt.fallback)
			if result != tt.expected {
				t.Errorf("getEnvInt() =%d, want %d", result, tt.expected)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	t.Run("returns default values when no environment variables are set", func(t *testing.T) {
		// Ensure a clean slate
		os.Unsetenv("PORT")
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("JWT_SECRET")
		os.Unsetenv("JWT_EXPIRY")

		cfg := Load()

		if cfg.Port != "8080" {
			t.Errorf("expected default Port '8080', got %q", cfg.Port)
		}
		if cfg.DatabaseURL != "postgres://user:password@localhost:5432/taskflow?sslmode=disable" {
			t.Errorf("expected default DatabaseURL, got %q", cfg.DatabaseURL)
		}
		if cfg.JWTSecret != "default-secret" {
			t.Errorf("expected default JWTSecret 'default-secret', got %q", cfg.JWTSecret)
		}
		if cfg.JWTExpiry != 24 {
			t.Errorf("expected default JWTExpiry 24, got %d", cfg.JWTExpiry)
		}

		// Note: JWTIssuer and JWTAudience will be empty strings ("") here
		// because they are not initialized in the Load() function.
	})

	t.Run("returns custom values when environment variables are set", func(t *testing.T) {
		t.Setenv("PORT", "9090")
		t.Setenv("DATABASE_URL", "postgres://custom:custom@localhost:5432/customdb")
		t.Setenv("JWT_SECRET", "super-secret-key")
		t.Setenv("JWT_EXPIRY", "48")

		cfg := Load()

		if cfg.Port != "9090" {
			t.Errorf("expected Port '9090', got %q", cfg.Port)
		}
		if cfg.DatabaseURL != "postgres://custom:custom@localhost:5432/customdb" {
			t.Errorf("expected custom DatabaseURL, got %q", cfg.DatabaseURL)
		}
		if cfg.JWTSecret != "super-secret-key" {
			t.Errorf("expected custom JWTSecret, got %q", cfg.JWTSecret)
		}
		if cfg.JWTExpiry != 48 {
			t.Errorf("expected custom JWTExpiry 48, got %d", cfg.JWTExpiry)
		}
	})
}
