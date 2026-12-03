package handlers

import (
	"context"

	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/google/uuid"
)

// --- Mock AuthService ---
type mockAuthService struct {
	RegisterFunc      func(ctx context.Context, email, password, name string) (*models.User, error)
	LoginFunc         func(ctx context.Context, email, password string) (string, error)
	ValidateTokenFunc func(ctx context.Context, token string) (uuid.UUID, error)
}

func (m *mockAuthService) Register(ctx context.Context, email, password, name string) (*models.User, error) {
	return m.RegisterFunc(ctx, email, password, name)
}
func (m *mockAuthService) Login(ctx context.Context, email, password string) (string, error) {
	return m.LoginFunc(ctx, email, password)
}
func (m *mockAuthService) ValidateToken(ctx context.Context, token string) (uuid.UUID, error) {
	return m.ValidateTokenFunc(ctx, token)
}

// --- Mock ProjectService ---
type mockProjectService struct {
	CreateFunc func(ctx context.Context, name, description string) (*models.Project, error)
	GetFunc    func(ctx context.Context, id uuid.UUID) (*models.Project, error)
	ListFunc   func(ctx context.Context) ([]*models.Project, error)
	DeleteFunc func(ctx context.Context, id uuid.UUID) error
}

func (m *mockProjectService) Create(ctx context.Context, name, description string) (*models.Project, error) {
	return m.CreateFunc(ctx, name, description)
}
func (m *mockProjectService) Get(ctx context.Context, id uuid.UUID) (*models.Project, error) {
	return m.GetFunc(ctx, id)
}
func (m *mockProjectService) List(ctx context.Context) ([]*models.Project, error) {
	return m.ListFunc(ctx)
}
func (m *mockProjectService) Delete(ctx context.Context, id uuid.UUID) error {
	return m.DeleteFunc(ctx, id)
}

// --- Mock TaskService ---
type mockTaskService struct {
	CreateFunc        func(ctx context.Context, projectID uuid.UUID, title, description string) (*models.Task, error)
	GetFunc           func(ctx context.Context, id uuid.UUID) (*models.Task, error)
	ListByProjectFunc func(ctx context.Context, projectID uuid.UUID) ([]*models.Task, error)
	UpdateStatusFunc  func(ctx context.Context, id uuid.UUID, status models.TaskStatus) error
	DeleteFunc        func(ctx context.Context, id uuid.UUID) error
}

func (m *mockTaskService) Create(ctx context.Context, projectID uuid.UUID, title, description string) (*models.Task, error) {
	return m.CreateFunc(ctx, projectID, title, description)
}
func (m *mockTaskService) Get(ctx context.Context, id uuid.UUID) (*models.Task, error) {
	return m.GetFunc(ctx, id)
}
func (m *mockTaskService) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*models.Task, error) {
	return m.ListByProjectFunc(ctx, projectID)
}
func (m *mockTaskService) UpdateStatus(ctx context.Context, id uuid.UUID, status models.TaskStatus) error {
	return m.UpdateStatusFunc(ctx, id, status)
}
func (m *mockTaskService) Delete(ctx context.Context, id uuid.UUID) error {
	return m.DeleteFunc(ctx, id)
}

/*
Wrote the tests using Go 1.22's native http.ServeMux
	to correctly simulate and populate r.PathValue.
*/
