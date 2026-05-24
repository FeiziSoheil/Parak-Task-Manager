package filters

import (
	"strings"

	"geo-task-manager/internal/domain"
)

// SortOrder allowed values.
const (
	SortAsc  = "asc"
	SortDesc = "desc"
)

// Allowed task sort fields (Mongo document keys).
var allowedTaskSortFields = map[string]struct{}{
	"created_at": {},
	"updated_at": {},
	"title":      {},
	"priority":   {},
	"status":     {},
}

// TaskQuery holds HTTP-level task search/filter parameters (mapped in delivery layer).
type TaskQuery struct {
	Status     string
	Priority   string
	ProjectID  string
	AssignedTo string
	Province   string
	City       string
	Query      string
	SortBy     string
	SortOrder  string
	Page       int
	Limit      int
}

// Normalize trims strings and applies default sort.
func (q *TaskQuery) Normalize() {
	q.Status = strings.TrimSpace(strings.ToUpper(q.Status))
	q.Priority = strings.TrimSpace(strings.ToUpper(q.Priority))
	q.SortBy = strings.TrimSpace(q.SortBy)
	if q.SortOrder == "" {
		q.SortOrder = SortDesc
	}
	q.SortOrder = strings.ToLower(strings.TrimSpace(q.SortOrder))
	q.Province = strings.TrimSpace(q.Province)
	q.City = strings.TrimSpace(q.City)
	q.Query = strings.TrimSpace(q.Query)
}

// ValidatedSortBy returns a safe Mongo sort field, defaulting to created_at.
func (q *TaskQuery) ValidatedSortBy() string {
	if q.SortBy == "" {
		return "created_at"
	}
	if _, ok := allowedTaskSortFields[q.SortBy]; ok {
		return q.SortBy
	}
	return "created_at"
}

// ToDomainStatus returns a domain TaskStatus pointer when set and valid.
func (q *TaskQuery) ToDomainStatus() (*domain.TaskStatus, error) {
	if q.Status == "" {
		return nil, nil
	}
	s := domain.TaskStatus(q.Status)
	if !s.IsValid() {
		return nil, domain.ErrInvalidStatus
	}
	return &s, nil
}

// ToDomainPriority returns a domain TaskPriority pointer when set and valid.
func (q *TaskQuery) ToDomainPriority() (*domain.TaskPriority, error) {
	if q.Priority == "" {
		return nil, nil
	}
	p := domain.TaskPriority(q.Priority)
	if !p.IsValid() {
		return nil, domain.ErrInvalidPriority
	}
	return &p, nil
}
