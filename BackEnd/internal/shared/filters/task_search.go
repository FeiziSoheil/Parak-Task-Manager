package filters

import (
	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/shared/pagination"
)

// ToTaskSearchFilter maps a normalized TaskQuery into a domain TaskSearchFilter.
func ToTaskSearchFilter(q TaskQuery) (domain.TaskSearchFilter, error) {
	status, err := q.ToDomainStatus()
	if err != nil {
		return domain.TaskSearchFilter{}, err
	}
	priority, err := q.ToDomainPriority()
	if err != nil {
		return domain.TaskSearchFilter{}, err
	}

	params := pagination.Params{Page: q.Page, Limit: q.Limit}
	params.Normalize()

	return domain.TaskSearchFilter{
		ProjectID:  q.ProjectID,
		AssignedTo: q.AssignedTo,
		Status:     status,
		Priority:   priority,
		Province:   q.Province,
		City:       q.City,
		Query:      q.Query,
		SortBy:     q.ValidatedSortBy(),
		SortOrder:  q.SortOrder,
		Page:       params.Page,
		Limit:      params.Limit,
	}, nil
}

// ApplyActorScope sets assigned_to scope for non-admin actors on search filters.
func ApplyActorScope(filter domain.TaskSearchFilter, actor domain.Actor) domain.TaskSearchFilter {
	if !actor.IsAdmin() {
		filter.AssignedTo = actor.UserID
	}
	return filter
}
