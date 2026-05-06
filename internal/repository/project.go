package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shinozakijo/task-management/internal/domain"
)

type projectRepository struct {
	db *pgxpool.Pool
}

func NewProjectRepository(db *pgxpool.Pool) domain.ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) Create(project *domain.Project) error {
	project.ID = uuid.New().String()
	query := `
		INSERT INTO projects (id, owner_id, name, description, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING created_at, updated_at
	`
	return r.db.QueryRow(context.Background(), query,
		project.ID, project.OwnerID, project.Name, project.Description, project.Status).Scan(&project.CreatedAt, &project.UpdatedAt)
}

func (r *projectRepository) FindByID(id string) (*domain.Project, error) {
	project := &domain.Project{}
	query := `
		SELECT id, owner_id, name, description, status, created_at, updated_at
		FROM projects WHERE id = $1
	`
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&project.ID, &project.OwnerID, &project.Name, &project.Description, &project.Status, &project.CreatedAt, &project.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // Project not found
		}
		return nil, err
	}
	return project, nil
}

func (r *projectRepository) FindByOwnerID(ownerID string, limit, offset int) ([]*domain.Project, error) {
	query := `
		SELECT id, owner_id, name, description, status, created_at, updated_at
		FROM projects WHERE owner_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(context.Background(), query, ownerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []*domain.Project
	for rows.Next() {
		p := &domain.Project{}
		if err := rows.Scan(&p.ID, &p.OwnerID, &p.Name, &p.Description, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, nil
}

func (r *projectRepository) Update(project *domain.Project) error {
	query := `
		UPDATE projects SET name = $1, description = $2, status = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING updated_at
	`

	return r.db.QueryRow(context.Background(), query, project.Name, project.Description, project.Status, project.ID).Scan(&project.UpdatedAt)
}

func (r *projectRepository) Delete(id string) error {
	query := `DELETE FROM projects WHERE id = $1`
	result, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
