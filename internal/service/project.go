package service

import (
	"fmt"

	"github.com/shinozakijo/task-management/internal/domain"
)

type projectService struct {
	projectRepo domain.ProjectRepository
}

func NewProjectService(projectRepo domain.ProjectRepository) domain.ProjectService {
	return &projectService{projectRepo: projectRepo}
}

func (s *projectService) CreateProject(ownerID, name, description string) (*domain.Project, error) {
	project := &domain.Project{
		OwnerID:     ownerID,
		Name:        name,
		Description: description,
		Status:      domain.ProjectStatusActive,
	}
	if err := s.projectRepo.Create(project); err != nil {
		return nil, fmt.Errorf("failed to create project: %w", err)
	}
	return project, nil
}

func (s *projectService) GetByID(id, requesterID string) (*domain.Project, error) {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != requesterID {
		return nil, domain.ErrUnauthorized
	}
	return project, nil
}

func (s *projectService) List(ownerID string, limit, offset int) ([]*domain.Project, error) {
	return s.projectRepo.FindByOwnerID(ownerID, limit, offset)
}

func (s *projectService) Update(id, requesterID, name, description string) (*domain.Project, error) {
	project, err := s.GetByID(id, requesterID)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != requesterID {
		return nil, domain.ErrUnauthorized
	}

	project.Name = name
	project.Description = description

	if err := s.projectRepo.Update(project); err != nil {
		return nil, fmt.Errorf("failed to update project: %w", err)
	}
	return project, nil
}

func (s *projectService) Delete(id, requesterID string) error {
	project, err := s.GetByID(id, requesterID)
	if err != nil {
		return err
	}
	if project.OwnerID != requesterID {
		return domain.ErrUnauthorized
	}

	return s.projectRepo.Delete(id)
}
