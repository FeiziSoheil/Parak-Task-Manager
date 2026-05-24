package domain

// GeoFilter scopes geo aggregation queries.
type GeoFilter struct {
	Province string
	City     string
	HasNear  bool
	NearLat  float64
	NearLng  float64
	RadiusKm float64
}

// UsesGeospatialQuery reports whether a radius-based geospatial query should run.
func (f GeoFilter) UsesGeospatialQuery() bool {
	return f.HasNear && f.RadiusKm > 0
}

// ProvinceStats holds aggregated user and task metrics for a geographic region.
type ProvinceStats struct {
	Province   string
	City       string
	Latitude   float64
	Longitude  float64
	Users      int64
	Tasks      int64
	Done       int64
	InProgress int64
	Todo       int64
}

// GeoLocationDetail is the drill-down view for users and tasks in one province and city.
type GeoLocationDetail struct {
	Province  string
	City      string
	Latitude  float64
	Longitude float64
	Summary   ProvinceStats
	Users     []User
	Tasks     []Task
}

// GeoAnalyticsRepository defines geo aggregation persistence (implemented in infrastructure).
type GeoAnalyticsRepository interface {
	AggregateLocations(filter GeoFilter) ([]ProvinceStats, error)
	GetLocationDetail(province, city string, page, limit int) (GeoLocationDetail, int64, error)
}
