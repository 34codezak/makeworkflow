package services

import (
	"context"
	"errors"

	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/34codezak/makeworkflow/internal/repositories"
	"github.com/google/uuid"
)

var ErrProjectNotFound = errors.New("project not found")

type ProjectService interface {
	Create(ctx context.Context, name, description string) (*models.Project, error)
	Get(ctx context.Context, id uuid.UUID) (*models.Project, error)
	List(ctx context.Context) ([]*models.Project, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type projectService struct {
	repo repositories.ProjectRepository
}

func NewProjectService(repo repositories.ProjectRepository) ProjectService {
	return &projectService{repo: repo}
}

func (s *projectService) Create(ctx context.Context, name, description string) (*models.Project, error) {
	p := &models.Project{Name: name, Description: description}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *projectService) Get(ctx context.Context, id uuid.UUID) (*models.Project, error) {
	p, err := s.repo.GetByID(ctx, id)

	if err != nil {
		return nil, ErrProjectNotFound
	}
	return p, nil
}

func (s *projectService) List(ctx context.Context) ([]*models.Project, error) {
	return s.repo.List(ctx)
}

func (s *projectService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
