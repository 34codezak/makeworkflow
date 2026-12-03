package services

import (
	"context"

	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/google/uuid"
)

// --- Mock UserRepository ---
type mockUserRepo struct {
	CreateFunc     func(ctx context.Context, u *models.User) error
	GetByEmailFunc func(ctx context.Context, email string) (*models.User, error)
	GetByIDFunc    func(ctx context.Context, id uuid.UUID) (*models.User, error)
}

func (m *mockUserRepo) Create(ctx context.Context, u *models.User) error {
	return m.CreateFunc(ctx, u)
}
func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return m.GetByEmailFunc(ctx, email)
}
func (m *mockUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return m.GetByIDFunc(ctx, id)
}

// --- Mock TaskRepository ---
type mockTaskRepo struct {
	CreateFunc        func(ctx context.Context, t *models.Task) error
	GetByIDFunc       func(ctx context.Context, id uuid.UUID) (*models.Task, error)
	ListByProjectFunc func(ctx context.Context, projectID uuid.UUID) ([]*models.Task, error)
	UpdateStatusFunc  func(ctx context.Context, id uuid.UUID, status models.TaskStatus) error
	DeleteFunc        func(ctx context.Context, id uuid.UUID) error
}

func (m *mockTaskRepo) Create(ctx context.Context, t *models.Task) error { return m.CreateFunc(ctx, t) }
func (m *mockTaskRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Task, error) {
	return m.GetByIDFunc(ctx, id)
}
func (m *mockTaskRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*models.Task, error) {
	return m.ListByProjectFunc(ctx, projectID)
}
func (m *mockTaskRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status models.TaskStatus) error {
	return m.UpdateStatusFunc(ctx, id, status)
}
func (m *mockTaskRepo) Delete(ctx context.Context, id uuid.UUID) error { return m.DeleteFunc(ctx, id) }

// --- Mock ProjectRepository ---
type mockProjectRepo struct {
	CreateFunc  func(ctx context.Context, p *models.Project) error
	GetByIDFunc func(ctx context.Context, id uuid.UUID) (*models.Project, error)
	ListFunc    func(ctx context.Context) ([]*models.Project, error)
	DeleteFunc  func(ctx context.Context, id uuid.UUID) error
}

func (m *mockProjectRepo) Create(ctx context.Context, p *models.Project) error {
	return m.CreateFunc(ctx, p)
}
func (m *mockProjectRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Project, error) {
	return m.GetByIDFunc(ctx, id)
}
func (m *mockProjectRepo) List(ctx context.Context) ([]*models.Project, error) {
	return m.ListFunc(ctx)
}
func (m *mockProjectRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.DeleteFunc(ctx, id)
}

/*

func TestCreateTask(t *testing.T) {
    // Arrange
    // Create mocked repository dependencies.

    // Act
    // Call the service.

    // Assert
    // Verify task creation and expected result.
}

*/
