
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
	ErrInvalidTaskStatus = errors.New("invalid task status")
)

type TaskService interface {
	Create(ctx context.Context, ownerID, projectID uuid.UUID, title, description string) (*models.Task, error)
	Get(ctx context.Context, ownerID, id uuid.UUID) (*models.Task, error)
	ListByProject(ctx context.Context, ownerID, projectID uuid.UUID) ([]*models.Task, error)
	UpdateStatus(ctx context.Context, ownerID, id uuid.UUID, status models.TaskStatus) error
	Delete(ctx context.Context, ownerID, id uuid.UUID) error
}

type taskService struct {
	taskRepo    repositories.TaskRepository
	projectRepo repositories.ProjectRepository
}

func NewTaskService(
	taskRepo repositories.TaskRepository,
	projectRepo repositories.ProjectRepository,
) TaskService {
	return &taskService{
		taskRepo:    taskRepo,
		projectRepo: projectRepo,
	}
}

func (s *taskService) Create(
	ctx context.Context,
	ownerID, projectID uuid.UUID,
	title, description string,
) (*models.Task, error) {
	// Confirm that the authenticated user owns the project.
	_, err := s.projectRepo.GetByID(ctx, projectID, ownerID)
	if err != nil {
		if errors.Is(err, repositories.ErrProjectNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("verify project ownership: %w", err)
	}

	t := &models.Task{
		Title:       title,
		Description: description,
		Status:      models.TaskStatusPending,
		ProjectID:   projectID,
	}

	if err := s.taskRepo.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	return t, nil
}

func (s *taskService) Get(
	ctx context.Context,
	ownerID, id uuid.UUID,
) (*models.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, id, ownerID)
	if err != nil {
		if errors.Is(err, repositories.ErrTaskNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, fmt.Errorf("get task: %w", err)
	}

	return task, nil
}

func (s *taskService) ListByProject(
	ctx context.Context,
	ownerID, projectID uuid.UUID,
) ([]*models.Task, error) {
	// Distinguish an inaccessible/nonexistent project from an empty task list.
	_, err := s.projectRepo.GetByID(ctx, projectID, ownerID)
	if err != nil {
		if errors.Is(err, repositories.ErrProjectNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("verify project ownership: %w", err)
	}

	tasks, err := s.taskRepo.ListByProject(ctx, projectID, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}

	return tasks, nil
}

func (s *taskService) UpdateStatus(
	ctx context.Context,
	ownerID, id uuid.UUID,
	status models.TaskStatus,
) error {
	switch status {
	case models.TaskStatusPending,
		models.TaskStatusInProcess,
		models.TaskStatusPaused,
		models.TaskStatusCanceled:
	default:
		return ErrInvalidTaskStatus
	}

	err := s.taskRepo.UpdateStatus(ctx, id, ownerID, status)
	if errors.Is(err, repositories.ErrTaskNotFound) {
		return ErrTaskNotFound
	}
	if err != nil {
		return fmt.Errorf("update task status: %w", err)
	}

	return nil
}

func (s *taskService) Delete(
	ctx context.Context,
	ownerID, id uuid.UUID,
) error {
	err := s.taskRepo.Delete(ctx, id, ownerID)
	if errors.Is(err, repositories.ErrTaskNotFound) {
		return ErrTaskNotFound
	}
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	return nil
}
