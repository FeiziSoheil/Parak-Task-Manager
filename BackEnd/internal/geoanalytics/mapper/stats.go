package mapper

import (
	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/geoanalytics/dto"
	taskmapper "geo-task-manager/internal/task/mapper"
	usermapper "geo-task-manager/internal/user/mapper"
)

func ToProvinceStats(s domain.ProvinceStats) dto.ProvinceStats {
	return dto.ProvinceStats{
		Province:   s.Province,
		City:       s.City,
		Latitude:   s.Latitude,
		Longitude:  s.Longitude,
		Users:      s.Users,
		Tasks:      s.Tasks,
		Done:       s.Done,
		InProgress: s.InProgress,
		Todo:       s.Todo,
	}
}

func ToProvinceStatsList(stats []domain.ProvinceStats) []dto.ProvinceStats {
	out := make([]dto.ProvinceStats, len(stats))
	for i := range stats {
		out[i] = ToProvinceStats(stats[i])
	}
	return out
}

func ToLocationDetailResponse(d domain.GeoLocationDetail) dto.LocationDetailResponse {
	return dto.LocationDetailResponse{
		Province:  d.Province,
		City:      d.City,
		Latitude:  d.Latitude,
		Longitude: d.Longitude,
		Summary:   ToProvinceStats(d.Summary),
		Users:     usermapper.ToUserListResponse(d.Users),
		Tasks:     taskmapper.ToList(d.Tasks),
	}
}
