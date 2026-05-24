package usecase

import (
	"geo-task-manager/internal/domain"
)

type Usecase struct {
	repo domain.DashboardRepository
}

func New(repo domain.DashboardRepository) *Usecase {
	return &Usecase{repo: repo}
}

func (uc *Usecase) AdminKPIs(actor domain.Actor) (*domain.AdminKPIs, error) {
	if err := actor.RequireAdmin(); err != nil {
		return nil, err
	}
	return uc.repo.AdminKPIs()
}
