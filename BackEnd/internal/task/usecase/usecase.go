package usecase

import (
	"strings"
	"time"

	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/shared/filters"
	"geo-task-manager/internal/shared/pagination"
	"geo-task-manager/internal/task/dto"
)

type Usecase struct {
	tasks    domain.TaskRepository
	search   domain.SearchRepository
	projects domain.ProjectRepository
	users    domain.UserRepository
}

func New(tasks domain.TaskRepository, search domain.SearchRepository, projects domain.ProjectRepository, users domain.UserRepository) *Usecase {
	return &Usecase{tasks: tasks, search: search, projects: projects, users: users}
}

func (uc *Usecase) Create(actor domain.Actor, adminID string, req dto.CreateTaskRequest) (*domain.Task, error) {
	if err := actor.RequireAdmin(); err != nil {
		return nil, err
	}
	priority := domain.TaskPriority(strings.ToUpper(req.Priority))
	if !priority.IsValid() {
		return nil, domain.ErrInvalidPriority
	}
	project, err := uc.projects.GetByID(req.ProjectID)
	if err != nil {
		return nil, err
	}
	if _, err := uc.users.GetByID(req.AssignedTo); err != nil {
		return nil, err
	}
	if !project.IsMember(req.AssignedTo) {
		if err := uc.projects.AddMember(req.ProjectID, req.AssignedTo); err != nil {
			return nil, err
		}
	}
	task := &domain.Task{
		Title:       req.Title,
		Description: req.Description,
		ProjectID:   req.ProjectID,
		AssignedTo:  req.AssignedTo,
		Status:      domain.TaskStatusTodo,
		Priority:    priority,
		DueDate:     req.DueDate,
		CreatedBy:   adminID,
	}
	if err := uc.tasks.Create(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (uc *Usecase) GetByID(id string) (*domain.Task, error) {
	return uc.tasks.GetByID(id)
}

// TaskDetail aggregates a task with related project, users, and project-level stats.
type TaskDetail struct {
	Task             *domain.Task
	Project          *domain.Project
	Assignee         *domain.User
	Creator          *domain.User
	ProjectTaskStats map[domain.TaskStatus]int64
}

func (uc *Usecase) GetDetail(actor domain.Actor, id string) (*TaskDetail, error) {
	task, err := uc.tasks.GetByID(id)
	if err != nil {
		return nil, err
	}
	if !actor.CanViewTask(task) {
		return nil, domain.ErrForbidden
	}

	project, err := uc.projects.GetByID(task.ProjectID)
	if err != nil {
		return nil, err
	}

	assignee, err := uc.users.GetByID(task.AssignedTo)
	if err != nil {
		return nil, err
	}

	creator, err := uc.users.GetByID(task.CreatedBy)
	if err != nil {
		return nil, err
	}

	stats, err := uc.tasks.CountByStatus(task.ProjectID)
	if err != nil {
		return nil, err
	}

	return &TaskDetail{
		Task:             task,
		Project:          project,
		Assignee:         assignee,
		Creator:          creator,
		ProjectTaskStats: stats,
	}, nil
}

func (uc *Usecase) Update(actor domain.Actor, id string, req dto.UpdateTaskRequest) (*domain.Task, error) {
	if err := actor.RequireAdmin(); err != nil {
		return nil, err
	}
	task, err := uc.tasks.GetByID(id)
	if err != nil {
		return nil, err
	}
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.AssignedTo != nil {
		project, err := uc.projects.GetByID(task.ProjectID)
		if err != nil {
			return nil, err
		}
		if !project.IsMember(*req.AssignedTo) {
			if err := uc.projects.AddMember(task.ProjectID, *req.AssignedTo); err != nil {
				return nil, err
			}
		}
		task.AssignedTo = *req.AssignedTo
	}
	if req.Priority != nil {
		p := domain.TaskPriority(strings.ToUpper(*req.Priority))
		if !p.IsValid() {
			return nil, domain.ErrInvalidPriority
		}
		task.Priority = p
	}
	if req.DueDate != nil {
		task.DueDate = req.DueDate
	}
	if err := uc.tasks.Update(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (uc *Usecase) UpdateStatus(actor domain.Actor, id string, req dto.UpdateStatusRequest) (*domain.Task, error) {
	task, err := uc.tasks.GetByID(id)
	if err != nil {
		return nil, err
	}
	if !actor.CanUpdateTaskStatus(task) {
		return nil, domain.ErrForbidden
	}
	status := domain.TaskStatus(strings.ToUpper(req.Status))
	if !status.IsValid() {
		return nil, domain.ErrInvalidStatus
	}
	task.Status = status
	task.UpdatedAt = time.Now()
	if err := uc.tasks.Update(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (uc *Usecase) Delete(actor domain.Actor, id string) error {
	if err := actor.RequireAdmin(); err != nil {
		return err
	}
	return uc.tasks.Delete(id)
}

func (uc *Usecase) List(actor domain.Actor, q dto.ListTasksQuery) ([]domain.Task, pagination.Meta, error) {
	fq := filters.TaskQuery{
		Status:     q.Status,
		Priority:   q.Priority,
		ProjectID:  q.ProjectID,
		AssignedTo: q.AssignedTo,
		Province:   q.Province,
		City:       q.City,
		Query:      q.Q,
		SortBy:     q.SortBy,
		SortOrder:  q.SortOrder,
		Page:       q.Page,
		Limit:      q.Limit,
	}
	fq.Normalize()

	searchFilter, err := filters.ToTaskSearchFilter(fq)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	searchFilter = filters.ApplyActorScope(searchFilter, actor)

	if searchFilter.NeedsAdvancedSearch() {
		tasks, total, err := uc.search.SearchTasks(searchFilter)
		if err != nil {
			return nil, pagination.Meta{}, err
		}
		return tasks, pagination.NewMeta(searchFilter.Page, searchFilter.Limit, total), nil
	}

	status, err := fq.ToDomainStatus()
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	priority, err := fq.ToDomainPriority()
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	filter := domain.TaskListFilter{
		ProjectID:  q.ProjectID,
		Status:     status,
		Priority:   priority,
		SortBy:     fq.ValidatedSortBy(),
		SortOrder:  fq.SortOrder,
		Page:       searchFilter.Page,
		Limit:      searchFilter.Limit,
	}
	if !actor.IsAdmin() {
		filter.AssignedTo = actor.UserID
	} else if q.AssignedTo != "" {
		filter.AssignedTo = q.AssignedTo
	}

	tasks, total, err := uc.tasks.List(filter)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return tasks, pagination.NewMeta(filter.Page, filter.Limit, total), nil
}
