package mapper

import (
	"geo-task-manager/internal/dashboard/dto"
	"geo-task-manager/internal/domain"
)

func ToAdminDashboard(kpis *domain.AdminKPIs) *dto.AdminDashboard {
	if kpis == nil {
		return nil
	}
	byStatus := make(map[string]int64, len(kpis.TasksByStatus))
	for status, count := range kpis.TasksByStatus {
		byStatus[string(status)] = count
	}
	return &dto.AdminDashboard{
		TotalUsers:    kpis.TotalUsers,
		TotalProjects: kpis.TotalProjects,
		TotalTasks:    kpis.TotalTasks,
		TasksByStatus: byStatus,
	}
}
