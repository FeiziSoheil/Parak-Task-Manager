package usecase

import (
	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/project/dto"
	"geo-task-manager/internal/shared/pagination"
)

type Usecase struct {
	projects domain.ProjectRepository
	users    domain.UserRepository
}

func New(projects domain.ProjectRepository, users domain.UserRepository) *Usecase {
	return &Usecase{projects: projects, users: users}
}

func (uc *Usecase) Create(actor domain.Actor, adminID string, req dto.CreateProjectRequest) (*domain.Project, error) {
	if err := actor.RequireAdmin(); err != nil {
		return nil, err
	}
	project := &domain.Project{
		Title:       req.Title,
		Description: req.Description,
		CreatedBy:   adminID,
		Members:     []string{},
	}
	if err := uc.projects.Create(project); err != nil {
		return nil, err
	}
	return project, nil
}

func (uc *Usecase) GetByID(actor domain.Actor, id string) (*domain.Project, error) {
	project, err := uc.projects.GetByID(id)
	if err != nil {
		return nil, err
	}
	if !actor.CanViewProject(project) {
		return nil, domain.ErrForbidden
	}
	return project, nil
}

func (uc *Usecase) Update(actor domain.Actor, id string, req dto.UpdateProjectRequest) (*domain.Project, error) {
	if err := actor.RequireAdmin(); err != nil {
		return nil, err
	}
	project, err := uc.projects.GetByID(id)
	if err != nil {
		return nil, err
	}
	if req.Title != nil {
		project.Title = *req.Title
	}
	if req.Description != nil {
		project.Description = *req.Description
	}
	if err := uc.projects.Update(project); err != nil {
		return nil, err
	}
	return project, nil
}

func (uc *Usecase) Delete(actor domain.Actor, id string) error {
	if err := actor.RequireAdmin(); err != nil {
		return err
	}
	return uc.projects.Delete(id)
}

func (uc *Usecase) List(actor domain.Actor, q dto.ListProjectsQuery) ([]domain.Project, pagination.Meta, error) {
	params := pagination.Params{Page: q.Page, Limit: q.Limit}
	params.Normalize()
	filter := domain.ProjectListFilter{Page: params.Page, Limit: params.Limit}
	if !actor.IsAdmin() {
		filter.MemberID = actor.UserID
	}
	projects, total, err := uc.projects.List(filter)
	if err != nil {
		return nil, pagination.Meta{}, err
	}
	return projects, pagination.NewMeta(params.Page, params.Limit, total), nil
}

func (uc *Usecase) AddMember(actor domain.Actor, projectID string, req dto.AddMemberRequest) error {
	if err := actor.RequireAdmin(); err != nil {
		return err
	}
	if _, err := uc.users.GetByID(req.UserID); err != nil {
		return err
	}
	if _, err := uc.projects.GetByID(projectID); err != nil {
		return err
	}
	return uc.projects.AddMember(projectID, req.UserID)
}

func (uc *Usecase) RemoveMember(actor domain.Actor, projectID, userID string) error {
	if err := actor.RequireAdmin(); err != nil {
		return err
	}
	return uc.projects.RemoveMember(projectID, userID)
}
