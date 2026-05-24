package dto

type AdminDashboard struct {
	TotalUsers    int64            `json:"total_users"`
	TotalProjects int64            `json:"total_projects"`
	TotalTasks    int64            `json:"total_tasks"`
	TasksByStatus map[string]int64 `json:"tasks_by_status"`
}
