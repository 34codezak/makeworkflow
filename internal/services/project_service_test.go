package services

import (
	"context"
	"errors"
	"testing"

	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/34codezak/makeworkflow/internal/repositories"
	"github.com/google/uuid"
)

func TestProjectService_Create(t *testing.T) {
	ctx := context.Background()
	repo := &mockProjectRepo{CreateFunc: func(ctx context.Context, p *models.Project) error { return nil }}
	svc := NewProjectService(repo)

	p, err := svc.Create(ctx, "Name", "Desc")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.Name != "Name" {
		t.Errorf("expected Name, got %s", p.Name)
	}
}

func TestProjectService_Get(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	t.Run("Not Found", func(t *testing.T) {
		repo := &mockProjectRepo{
			GetByIDFunc: func(ctx context.Context, id uuid.UUID) (*models.Project, error) {
				return nil, repositories.ErrProjectNotFound
			},
		}
		svc := NewProjectService(repo)
		_, err := svc.Get(ctx, id)
		if !errors.Is(err, ErrProjectNotFound) {
			t.Errorf("expected ErrProjectNotFound, got %v", err)
		}
	})
}
