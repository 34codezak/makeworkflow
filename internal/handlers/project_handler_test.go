package handlers

import (
	"bytes"
	// "encoding/json"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/34codezak/makeworkflow/internal/services"
)


func TestProjectHandler_Get(t *testing.T) {
	mockID := uuid.New()
	mockSvc := &mockProjectService{
		GetFunc: func(ctx context.Context, id uuid.UUID) (*models.Project, error) {
			if id == mockID {
				return &models.Project{ID: id, Name: "Test Project"}, nil
			}
			return nil, services.ErrProjectNotFound
		},
	}
	h := NewProjectHandler(mockSvc)

	// Using Go 1.22 ServeMux to correctly populate r.PathValue("id")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/projects/{id}", h.Get)

	t.Run("Found", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/projects/"+mockID.String(), nil)
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rr.Code)
		}
	})

	t.Run("Not Found", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/projects/"+uuid.NewString(), nil)
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", rr.Code)
		}
	})
	
	t.Run("Invalid UUID", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/projects/not-a-uuid", nil)
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", rr.Code)
		}
	})
}

func TestProjectHandler_Create(t *testing.T) {
	mockSvc := &mockProjectService{
		CreateFunc: func(ctx context.Context, name, description string) (*models.Project, error) {
			return &models.Project{ID: uuid.New(), Name: name, Description: description}, nil
		},
	}
	h := NewProjectHandler(mockSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/projects", h.Create)

	body := `{"name":"New Project","description":"Desc"}`
	req := httptest.NewRequest("POST", "/api/v1/projects", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", rr.Code)
	}
}