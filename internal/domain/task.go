package domain

import "time"

type TaskStatus string
type TaskPriority string

const (
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusDone       TaskStatus = "done"

	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
)

type Task struct {
	ID          string       `json:"id"`
	ProjectID   string       `json:"project_id"`
	AssigneeID  string       `json:"assignee_id,omitempty"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Status      TaskStatus   `json:"status"`
	Priority    TaskPriority `json:"priority"`
	DueDate     time.Time    `json:"due_date,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type TaskRepository interface {
	Create(task *Task) error
	FindByID(id string) (*Task, error)
	FindByProjectID(projectID string, limit, offset int) ([]*Task, error)
	Update(task *Task) error
	UpdateStatus(id string, status TaskStatus) error
	Delete(id string) error
}

type TaskService interface {
	Create(projectID, requesterID, title, description string, priority TaskPriority, assigneeID *string, dueDate *time.Time) (*Task, error)
	GetByID(id, requesterID string) (*Task, error)
	List(projectID string, limit, offset int) ([]*Task, error)
	Update(id, requesterID string, update map[string]interface{}) (*Task, error)
	UpdateStatus(id string, status TaskStatus) (*Task, error)
	Delete(id, requesterID string) error
}
