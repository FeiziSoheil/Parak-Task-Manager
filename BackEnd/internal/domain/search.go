package domain

// TaskSearchFilter holds task search criteria for compound queries.
type TaskSearchFilter struct {
	ProjectID  string
	AssignedTo string
	Status     *TaskStatus
	Priority   *TaskPriority
	Province   string
	City       string
	Query      string
	SortBy     string
	SortOrder  string
	Page       int
	Limit      int
}

// NeedsAdvancedSearch reports whether compound search (geo join or text) is required.
func (f TaskSearchFilter) NeedsAdvancedSearch() bool {
	return f.Province != "" || f.City != "" || f.Query != ""
}

// SearchRepository defines advanced task search persistence (implemented in infrastructure).
type SearchRepository interface {
	SearchTasks(filter TaskSearchFilter) ([]Task, int64, error)
}
