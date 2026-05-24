package dto

type SearchTasksQuery struct {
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
