package service

import (
	"fmt"
	"time"

	"github.com/shinozakijo/task-management/internal/domain"
)

type taskService struct {
	taskRepo    domain.TaskRepository
	projectRepo domain.ProjectRepository
}

func NewTaskService(taskRepo domain.TaskRepository, projectRepo domain.ProjectRepository) domain.TaskService {
	return &taskService{taskRepo: taskRepo, projectRepo: projectRepo}
}

func (s *taskService) Create(projectID, requesterID, title, description string, priority domain.TaskPriority, assigneeID *string, dueDate *time.Time) (*domain.Task, error) {
	project, err := s.projectRepo.FindByID(projectID)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != requesterID {
		return nil, domain.ErrUnauthorized
	}

	task := &domain.Task{
		ProjectID:   projectID,
		Title:       title,
		Description: description,
		Status:      domain.TaskStatusTodo,
		Priority:    priority,
	}
	if assigneeID != nil {
		task.AssigneeID = *assigneeID
	}
	if dueDate != nil {
		task.DueDate = *dueDate
	}
	if err := s.taskRepo.Create(task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}
	return task, nil
}

func (s *taskService) GetByID(id, requesterID string) (*domain.Task, error) {
	return s.taskRepo.FindByID(id)
}

func (s *taskService) List(projectID string, limit, offset int) ([]*domain.Task, error) {
	return s.taskRepo.FindByProjectID(projectID, limit, offset)
}

func (s *taskService) Update(id, requesterID string, updates map[string]interface{}) (*domain.Task, error) {
	task, err := s.taskRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	project, err := s.projectRepo.FindByID(task.ProjectID)
	if err != nil {
		return nil, err
	}
	if project.OwnerID != requesterID {
		return nil, domain.ErrUnauthorized
	}

	if title, ok := updates["title"].(string); ok {
		task.Title = title
	}
	if description, ok := updates["description"].(string); ok {
		task.Description = description
	}
	if priority, ok := updates["priority"].(domain.TaskPriority); ok {
		task.Priority = priority
	}
	if assigneeID, ok := updates["assignee_id"].(string); ok {
		task.AssigneeID = assigneeID
	}
	if dueDate, ok := updates["due_date"].(time.Time); ok {
		task.DueDate = dueDate
	}

	if err := s.taskRepo.Update(task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}
	return task, nil
}

func (s *taskService) UpdateStatus(id string, status domain.TaskStatus) (*domain.Task, error) {
	if err := s.taskRepo.UpdateStatus(id, status); err != nil {
		return nil, err
	}
	return s.taskRepo.FindByID(id)
}

func (s *taskService) Delete(id, requesterID string) error {
	task, err := s.taskRepo.FindByID(id)
	if err != nil {
		return err
	}
	project, err := s.projectRepo.FindByID(task.ProjectID)
	if err != nil {
		return err
	}
	if project.OwnerID != requesterID {
		return domain.ErrUnauthorized
	}
	return s.taskRepo.Delete(id)
}
