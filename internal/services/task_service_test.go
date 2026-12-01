package services

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/34codezak/makeworkflow/internal/repositories"
)

func TestTaskService_Create(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		taskRepo := &mockTaskRepo{CreateFunc: func(ctx context.Context, t *models.Task) error { return nil }}
		projectRepo := &mockProjectRepo{
			GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Project, error) {
				return &models.Project{ID: id}, nil
			},
		}
		svc := NewTaskService(taskRepo, projectRepo)
		task, err := svc.Create(ctx, projectID, "Title", "Desc")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if task.Title != "Title" {
			t.Errorf("expected Title, got %s", task.Title)
		}
	})

	t.Run("Project Not Found", func(t *testing.T) {
		taskRepo := &mockTaskRepo{}
		projectRepo := &mockProjectRepo{
			GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Project, error) {
				// Return the repository error
				return nil, repositories.ErrProjectNotFound
			},
		}
		svc := NewTaskService(taskRepo, projectRepo)
		_, err := svc.Create(ctx, projectID, "Title", "Desc")
		
		// The service maps repo errors to its own ErrProjectNotFound
		if !errors.Is(err, ErrProjectNotFound) { 
			t.Errorf("expected ErrProjectNotFound, got %v", err)
		}
	})
}

func TestTaskService_Get(t *testing.T) {
	ctx := context.Background()
	taskID := uuid.New()

	t.Run("Not Found", func(t *testing.T) {
		taskRepo := &mockTaskRepo{
			GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Task, error) {
				// Return the repository error
				return nil, repositories.ErrTaskNotFound
			},
		}
		svc := NewTaskService(taskRepo, &mockProjectRepo{})
		_, err := svc.Get(ctx, taskID)
		
		// The service maps repo errors to its own ErrTaskNotFound
		if !errors.Is(err, ErrTaskNotFound) {
			t.Errorf("expected ErrTaskNotFound, got %v", err)
		}
	})
}