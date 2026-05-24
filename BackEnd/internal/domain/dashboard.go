package domain

// AdminKPIs holds system-wide dashboard aggregates for administrators.
type AdminKPIs struct {
	TotalUsers    int64
	TotalProjects int64
	TotalTasks    int64
	TasksByStatus map[TaskStatus]int64
}

// DashboardRepository defines dashboard aggregation persistence (implemented in infrastructure).
type DashboardRepository interface {
	AdminKPIs() (*AdminKPIs, error)
}
