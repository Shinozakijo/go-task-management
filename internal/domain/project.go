package domain

import "time"

type ProjectStatus string

const (
	ProjectStatusActive   ProjectStatus = "active"
	ProjectStatusArchived ProjectStatus = "archived"
)

type Project struct {
	ID          string        `json:"id"`
	OwnerID     string        `json:"owner_id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Status      ProjectStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type ProjectRepository interface {
	Create(project *Project) error
	FindByID(id string) (*Project, error)
	FindByOwnerID(ownerID string, limit, offset int) ([]*Project, error)
	Update(project *Project) error
	Delete(id string) error
}

type ProjectService interface {
	CreateProject(ownerID, name, description string) (*Project, error)
	GetByID(id, requesterID string) (*Project, error)
	List(ownerID string, limit, offset int) ([]*Project, error)
	Update(id, requesterID, name, description string) (*Project, error)
	Delete(id, requesterID string) error
}
