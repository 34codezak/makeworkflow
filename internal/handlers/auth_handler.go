/*
This is the HTTP layer.
Handler parses the request, validates input, calls a service,
	and writes the JSON response and status code.
	It knows about HTTP but not about SQL.
*/

// register, login, refresh, etc.

package handlers

import (
	"encoding/json"
	"net/http"
	"errors"

	"github.com/34codezak/makeworkflow/internal/services"
)

type AuthHandler struct {
	authService services.AuthService
}

func NewAuthHandler(svc services.AuthService) *AuthHandler {
	return &AuthHandler{authService: svc}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email or password is required")
		return
	}

	user, err := h.authService.Register(r.Context(), req.Email, req.Password, req.Name)

		if err != nil {
	    	switch {
	    	case errors.Is(err, services.ErrUserExists):
	        	writeError(w, http.StatusConflict, "user with this email already exists")
	    	case errors.Is(err, services.ErrInvalidInput):
	        	writeError(w, http.StatusBadRequest, "invalid registration details")
	    	case errors.Is(err, services.ErrWeakPassword):
	        	writeError(w, http.StatusBadRequest, "password does not meet requirements")
	    	default:
	        	writeError(w, http.StatusInternalServerError, "failed to register")
	    }
	    return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	token, err := h.authService.Login(r.Context(), req.Email, req.Password)

	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}
