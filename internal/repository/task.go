package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shinozakijo/task-management/internal/domain"
)

type taskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) domain.TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(task *domain.Task) error {
	task.ID = uuid.New().String()
	query := `
		INSERT INTO tasks (id, project_id, assignee_id, title, description, status, priority, due_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		RETURNING created_at, updated_at
	`
	return r.db.QueryRow(context.Background(), query,
		task.ID, task.ProjectID, task.AssigneeID, task.Title, task.Description, task.Status, task.Priority, task.DueDate).Scan(&task.CreatedAt, &task.UpdatedAt)
}

func (r *taskRepository) FindByID(id string) (*domain.Task, error) {
	task := &domain.Task{}
	query := `
		SELECT id, project_id, assignee_id, title, description, status, priority, due_date, created_at, updated_at
		FROM tasks WHERE id = $1
	`
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&task.ID, &task.ProjectID, &task.AssigneeID, &task.Title, &task.Description,
		&task.Status, &task.Priority, &task.DueDate, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Task not found
		}
		return nil, err
	}
	return task, nil
}

func (r *taskRepository) FindByProjectID(projectID string, limit, offset int) ([]*domain.Task, error) {
	query := `
		SELECT id, project_id, assignee_id, title, description, status, priority, due_date, created_at, updated_at
		FROM tasks WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(context.Background(), query, projectID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		task := &domain.Task{}
		if err := rows.Scan(
			&task.ID, &task.ProjectID, &task.AssigneeID, &task.Title, &task.Description,
			&task.Status, &task.Priority, &task.DueDate, &task.CreatedAt, &task.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (r *taskRepository) Update(task *domain.Task) error {
	query := `
		UPDATE tasks SET assignee_id = $1, title = $2, description = $3, status = $4, priority = $5, due_date = $6, updated_at = NOW()
		WHERE id = $7
		RETURNING updated_at
	`
	return r.db.QueryRow(context.Background(), query,
		task.AssigneeID, task.Title, task.Description, task.Status, task.Priority, task.DueDate, task.ID).Scan(&task.UpdatedAt)
}

func (r *taskRepository) UpdateStatus(id string, status domain.TaskStatus) error {
	query := `
		UPDATE tasks SET status = $1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.Exec(context.Background(), query, status, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound // Task not found
	}
	return nil
}

func (r *taskRepository) Delete(id string) error {
	query := `DELETE FROM tasks WHERE id = $1`
	result, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound // Task not found
	}
	return nil
}
