package dto

import "time"

// ProjectMemberSummary is a lightweight user view embedded in project responses.
type ProjectMemberSummary struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
}

type ProjectResponse struct {
	ID          string                 `json:"id"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	CreatedBy   string                 `json:"created_by"`
	Members     []ProjectMemberSummary `json:"members"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

type CreateProjectRequest struct {
	Title       string `json:"title" validate:"required,min=2,max=200"`
	Description string `json:"description" validate:"max=2000"`
}

type UpdateProjectRequest struct {
	Title       *string `json:"title" validate:"omitempty,min=2,max=200"`
	Description *string `json:"description" validate:"omitempty,max=2000"`
}

type AddMemberRequest struct {
	UserID string `json:"user_id" validate:"required"`
}

type ListProjectsQuery struct {
	Page  int `form:"page"`
	Limit int `form:"limit"`
}
