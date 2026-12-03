package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/34codezak/makeworkflow/internal/repositories"
	"github.com/google/uuid"
)

var (
	ErrTaskNotFound    = errors.New("task not found")
	ErrProjectNotFound = errors.New("project not found")
)

type TaskService interface {
	Create(ctx context.Context, projectID uuid.UUID, title, description string) (*models.Task, error)

	Get(ctx context.Context, id uuid.UUID) (*models.Task, error)

	ListByProject(ctx context.Context, projectID uuid.UUID) ([]*models.Task, error)

	UpdateStatus(ctx context.Context, id uuid.UUID, status models.TaskStatus) error

	Delete(ctx context.Context, id uuid.UUID) error
}

type taskService struct {
	taskRepo    repositories.TaskRepository
	projectRepo repositories.ProjectRepository
}

func NewTaskService(taskRepo repositories.TaskRepository, projectRepo repositories.ProjectRepository) TaskService {
	return &taskService{taskRepo: taskRepo, projectRepo: projectRepo}
}

func (s *taskService) Create(ctx context.Context, projectID uuid.UUID, title, description string) (*models.Task, error) {
	// Verirfy project exists
	if _, err := s.projectRepo.GetByID(ctx, projectID); err != nil {
		return nil, ErrProjectNotFound
	}

	t := &models.Task{
		Title:       title,
		Description: description,
		Status:      models.TaskStatusPending,
		ProjectID:   projectID,
	}

	if err := s.taskRepo.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *taskService) Get(ctx context.Context, id uuid.UUID) (*models.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrTaskNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, fmt.Errorf("get task: %w", err)
	}
	if _, err := s.projectRepo.GetByID(ctx, task.ProjectID); err != nil {
		if errors.Is(err, repositories.ErrProjectNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("check project existence: %w", err)
	}
	return task, nil
}

func (s *taskService) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*models.Task, error) {
	return s.taskRepo.ListByProject(ctx, projectID)
}

func (s *taskService) UpdateStatus(ctx context.Context, id uuid.UUID, status models.TaskStatus) error {
	_, err := s.taskRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	return s.taskRepo.UpdateStatus(ctx, id, status)
}

func (s *taskService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.taskRepo.Delete(ctx, id)
}

// Training Day 8
