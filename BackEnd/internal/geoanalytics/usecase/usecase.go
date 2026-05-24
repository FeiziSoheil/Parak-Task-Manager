package usecase

import (
	"strings"

	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/geoanalytics/dto"
	"geo-task-manager/internal/shared/pagination"
)

type Usecase struct {
	repo domain.GeoAnalyticsRepository
}

func New(repo domain.GeoAnalyticsRepository) *Usecase {
	return &Usecase{repo: repo}
}

func (uc *Usecase) GetStats(actor domain.Actor, q dto.GeoAnalyticsQuery) ([]domain.ProvinceStats, error) {
	if err := actor.RequireAdmin(); err != nil {
		return nil, err
	}
	filter := domain.GeoFilter{
		Province: strings.TrimSpace(q.Province),
		City:     strings.TrimSpace(q.City),
	}
	if q.RadiusKm > 0 && q.Lat != nil && q.Lng != nil {
		filter.HasNear = true
		filter.NearLat = *q.Lat
		filter.NearLng = *q.Lng
		filter.RadiusKm = q.RadiusKm
	}
	return uc.repo.AggregateLocations(filter)
}

func (uc *Usecase) GetLocationDetail(actor domain.Actor, q dto.LocationDetailQuery) (domain.GeoLocationDetail, pagination.Meta, error) {
	if err := actor.RequireAdmin(); err != nil {
		return domain.GeoLocationDetail{}, pagination.Meta{}, err
	}
	province := strings.TrimSpace(q.Province)
	city := strings.TrimSpace(q.City)
	if province == "" || city == "" {
		return domain.GeoLocationDetail{}, pagination.Meta{}, domain.ErrInvalidInput
	}
	detail, total, err := uc.repo.GetLocationDetail(province, city, q.Page, q.Limit)
	if err != nil {
		return domain.GeoLocationDetail{}, pagination.Meta{}, err
	}
	params := pagination.Params{Page: q.Page, Limit: q.Limit}
	params.Normalize()
	meta := pagination.NewMeta(params.Page, params.Limit, total)
	return detail, meta, nil
}
