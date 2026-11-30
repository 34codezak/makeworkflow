package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/34codezak/makeworkflow/internal/services"
)

func TestTaskHandler_UpdateStatus(t *testing.T) {
	mockID := uuid.New()
	mockSvc := &mockTaskService{
		UpdateStatusFunc: func(ctx context.Context, id uuid.UUID, status models.TaskStatus) error {
			if id == mockID {
				return nil
			}
			return services.ErrTaskNotFound
		},
	}
	h := NewTaskHandler(mockSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("PATCH /api/v1/tasks/{id}/status", h.UpdateStatus)

	t.Run("Success", func(t *testing.T) {
		body := `{"status":"in_progress"}`
		req := httptest.NewRequest("PATCH", "/api/v1/tasks/"+mockID.String()+"/status", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		
		mux.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected 200, got %d. Body: %s", rr.Code, rr.Body.String())
		}
	})

	t.Run("Not Found", func(t *testing.T) {
		body := `{"status":"done"}`
		req := httptest.NewRequest("PATCH", "/api/v1/tasks/"+uuid.NewString()+"/status", bytes.NewReader([]byte(body)))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		
		mux.ServeHTTP(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", rr.Code)
		}
	})
}

func TestTaskHandler_Delete(t *testing.T) {
	mockID := uuid.New()
	mockSvc := &mockTaskService{
		DeleteFunc: func(ctx context.Context, id uuid.UUID) error {
			if id == mockID {
				return nil
			}
			return services.ErrTaskNotFound
		},
	}
	h := NewTaskHandler(mockSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v1/tasks/{id}", h.Delete)

	req := httptest.NewRequest("DELETE", "/api/v1/tasks/"+mockID.String(), nil)
	rr := httptest.NewRecorder()
	
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", rr.Code)
	}
}