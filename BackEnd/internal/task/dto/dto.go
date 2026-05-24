package dto

import "time"

type TaskResponse struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	ProjectID   string     `json:"project_id"`
	AssignedTo  string     `json:"assigned_to"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	CreatedBy   string     `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateTaskRequest struct {
	Title       string     `json:"title" validate:"required,min=2,max=200"`
	Description string     `json:"description" validate:"max=2000"`
	ProjectID   string     `json:"project_id" validate:"required"`
	AssignedTo  string     `json:"assigned_to" validate:"required"`
	Priority    string     `json:"priority" validate:"required,oneof=LOW MEDIUM HIGH"`
	DueDate     *time.Time `json:"due_date"`
}

type UpdateTaskRequest struct {
	Title       *string    `json:"title" validate:"omitempty,min=2,max=200"`
	Description *string    `json:"description" validate:"omitempty,max=2000"`
	AssignedTo  *string    `json:"assigned_to"`
	Priority    *string    `json:"priority" validate:"omitempty,oneof=LOW MEDIUM HIGH"`
	DueDate     *time.Time `json:"due_date"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=TODO IN_PROGRESS DONE"`
}

type ListTasksQuery struct {
	ProjectID  string `form:"project_id"`
	AssignedTo string `form:"assigned_to"`
	Status     string `form:"status"`
	Priority   string `form:"priority"`
	Province   string `form:"province"`
	City       string `form:"city"`
	Q          string `form:"q"`
	SortBy     string `form:"sort_by"`
	SortOrder  string `form:"sort_order"`
	Page       int    `form:"page"`
	Limit      int    `form:"limit"`
}

// TaskUserSummary is a lightweight user view embedded in task detail responses.
type TaskUserSummary struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Province string `json:"province"`
	City     string `json:"city"`
}

// TaskProjectSummary is a lightweight project view embedded in task detail responses.
type TaskProjectSummary struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	MemberCount int    `json:"member_count"`
}

// TaskStatusCounts holds task counts grouped by status for a project.
type TaskStatusCounts struct {
	Todo       int64 `json:"todo"`
	InProgress int64 `json:"in_progress"`
	Done       int64 `json:"done"`
	Total      int64 `json:"total"`
}

// TaskDetailResponse is the enriched single-task payload for detail views.
type TaskDetailResponse struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	ProjectID   string     `json:"project_id"`
	AssignedTo  string     `json:"assigned_to"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	CreatedBy   string     `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Project          TaskProjectSummary `json:"project"`
	Assignee         TaskUserSummary    `json:"assignee"`
	Creator          TaskUserSummary    `json:"creator"`
	ProjectTaskStats TaskStatusCounts   `json:"project_task_stats"`
}
