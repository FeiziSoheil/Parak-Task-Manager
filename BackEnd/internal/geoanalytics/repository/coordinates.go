package repository

import "geo-task-manager/internal/domain"

// coordsFromGroup maps aggregated averages to API fields; ignores invalid/zero pairs.
func coordsFromGroup(lat, lng float64) (latitude, longitude float64) {
	if !validCoordinatePair(lat, lng) {
		return 0, 0
	}
	return lat, lng
}

func validCoordinatePair(lat, lng float64) bool {
	if lat == 0 && lng == 0 {
		return false
	}
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

func applyCoords(stats *domain.ProvinceStats, lat, lng float64) {
	stats.Latitude, stats.Longitude = coordsFromGroup(lat, lng)
}
