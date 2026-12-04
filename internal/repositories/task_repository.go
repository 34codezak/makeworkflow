
package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/34codezak/makeworkflow/internal/models"
	"github.com/google/uuid"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskRepository interface {
	Create(ctx context.Context, t *models.Task) error
	GetByID(ctx context.Context, id, ownerID uuid.UUID) (*models.Task, error)
	ListByProject(ctx context.Context, projectID, ownerID uuid.UUID) ([]*models.Task, error)
	UpdateStatus(ctx context.Context, id, ownerID uuid.UUID, status models.TaskStatus) error
	Delete(ctx context.Context, id, ownerID uuid.UUID) error
}

type taskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(ctx context.Context, t *models.Task) error {
	t.ID = uuid.New()
	t.CreatedAt = time.Now()
	t.UpdatedAt = t.CreatedAt

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO tasks
			(id, title, description, status, project_id)
		 VALUES ($1, $2, $3, $4, $5)`,
		t.ID, t.Title, t.Description, t.Status, t.ProjectID,
	)

	return err
}

func (r *taskRepository) GetByID(
	ctx context.Context,
	id, ownerID uuid.UUID,
) (*models.Task, error) {
	t := &models.Task{}

	err := r.db.QueryRowContext(ctx,
		`SELECT t.id, t.title, t.description, t.status,
		        t.project_id, t.created_at, t.updated_at
		 FROM tasks t
		 JOIN projects p ON p.id = t.project_id
		 WHERE t.id = $1 AND p.owner_id = $2`,
		id, ownerID,
	).Scan(
		&t.ID, &t.Title, &t.Description, &t.Status,
		&t.ProjectID, &t.CreatedAt, &t.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}

	return t, nil
}

func (r *taskRepository) ListByProject(
	ctx context.Context,
	projectID, ownerID uuid.UUID,
) ([]*models.Task, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, t.title, t.description, t.status,
		        t.project_id, t.created_at, t.updated_at
		 FROM tasks t
		 JOIN projects p ON p.id = t.project_id
		 WHERE t.project_id = $1 AND p.owner_id = $2
		 ORDER BY t.created_at DESC`,
		projectID, ownerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*models.Task, 0)

	for rows.Next() {
		t := &models.Task{}

		if err := rows.Scan(
			&t.ID, &t.Title, &t.Description, &t.Status,
			&t.ProjectID, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}

		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *taskRepository) UpdateStatus(
	ctx context.Context,
	id, ownerID uuid.UUID,
	status models.TaskStatus,
) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE tasks
		 SET status = $1, updated_at = NOW()
		 WHERE id = $2
		   AND EXISTS (
		       SELECT 1 FROM projects p
		       WHERE p.id = tasks.project_id
		         AND p.owner_id = $3
		   )`,
		status, id, ownerID,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrTaskNotFound
	}

	return nil
}

func (r *taskRepository) Delete(
	ctx context.Context,
	id, ownerID uuid.UUID,
) error {
	result, err := r.db.ExecContext(ctx,
		`DELETE FROM tasks
		 WHERE id = $1
		   AND EXISTS (
		       SELECT 1 FROM projects p
		       WHERE p.id = tasks.project_id
		         AND p.owner_id = $2
		   )`,
		id, ownerID,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrTaskNotFound
	}

	return nil
}
