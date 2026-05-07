package handler

import (
	"time"

	"github.com/shinozakijo/task-management/internal/domain"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type RegisterResponse struct {
	User *domain.User `json:"user"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type CreateProjectRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateProjectRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type ProjectResponse struct {
	Project *domain.Project `json:"project"`
}

type ProjectListResponse struct {
	Projects []*domain.Project `json:"projects"`
}

type CreateTaskRequest struct {
	Title       string              `json:"title" binding:"required"`
	Description string              `json:"description"`
	Priority    domain.TaskPriority `json:"priority"`
	AssigneeID  string              `json:"assignee_id"`
	DueDate     time.Time           `json:"due_date"`
}

type UpdateTaskRequest struct {
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Priority    domain.TaskPriority `json:"priority"`
	AssigneeID  string              `json:"assignee_id"`
	DueDate     time.Time           `json:"due_date"`
}

type UpdateTaskStatusRequest struct {
	Status domain.TaskStatus `json:"status" binding:"required"`
}

type TaskResponse struct {
	Data *domain.Task `json:"data"`
}

type TaskListResponse struct {
	Data []*domain.Task `json:"data"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
