package usecase

import (
	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/search/dto"
	"geo-task-manager/internal/shared/filters"
	"geo-task-manager/internal/shared/pagination"
)

type Usecase struct {
	repo domain.SearchRepository
}

func New(repo domain.SearchRepository) *Usecase {
	return &Usecase{repo: repo}
}

func (uc *Usecase) Search(actor domain.Actor, q dto.SearchTasksQuery) ([]domain.Task, pagination.Meta, error) {
	filter, err := toTaskSearchFilter(q)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	filter = filters.ApplyActorScope(filter, actor)

	tasks, total, err := uc.repo.SearchTasks(filter)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	params := pagination.Params{Page: filter.Page, Limit: filter.Limit}
	return tasks, pagination.NewMeta(params.Page, params.Limit, total), nil
}
