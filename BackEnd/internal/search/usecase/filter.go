package usecase

import (
	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/search/dto"
	"geo-task-manager/internal/shared/filters"
)

func toTaskSearchFilter(q dto.SearchTasksQuery) (domain.TaskSearchFilter, error) {
	fq := filters.TaskQuery{
		ProjectID:  q.ProjectID,
		AssignedTo: q.AssignedTo,
		Status:     q.Status,
		Priority:   q.Priority,
		Province:   q.Province,
		City:       q.City,
		Query:      q.Q,
		SortBy:     q.SortBy,
		SortOrder:  q.SortOrder,
		Page:       q.Page,
		Limit:      q.Limit,
	}
	fq.Normalize()
	return filters.ToTaskSearchFilter(fq)
}
