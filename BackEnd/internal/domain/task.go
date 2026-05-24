package domain

import "time"

// Task represents a unit of work within a project.
type Task struct {
	ID          string
	Title       string
	Description string
	ProjectID   string
	AssignedTo  string
	Status      TaskStatus
	Priority    TaskPriority
	DueDate     *time.Time
	CreatedBy   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TaskRepository defines persistence operations for tasks.
type TaskRepository interface {
	Create(task *Task) error
	GetByID(id string) (*Task, error)
	Update(task *Task) error
	Delete(id string) error
	List(filter TaskListFilter) ([]Task, int64, error)
	CountByStatus(projectID string) (map[TaskStatus]int64, error)
}

// TaskListFilter holds query options for listing tasks.
type TaskListFilter struct {
	ProjectID  string
	AssignedTo string
	Status     *TaskStatus
	Priority   *TaskPriority
	CreatedBy  string
	Page       int
	Limit      int
	SortBy     string
	SortOrder  string
}
