package domain

// GeoLocation stores coordinates as [longitude, latitude] per GeoJSON Point spec.
type GeoLocation struct {
	Type        string
	Coordinates []float64
}

// NewGeoLocation creates a Point location with longitude and latitude.
func NewGeoLocation(longitude, latitude float64) GeoLocation {
	return GeoLocation{
		Type:        GeoLocationTypePoint,
		Coordinates: []float64{longitude, latitude},
	}
}

// IsValid reports whether the location has the correct type and two coordinates.
func (g GeoLocation) IsValid() bool {
	if g.Type != GeoLocationTypePoint {
		return false
	}
	if len(g.Coordinates) != 2 {
		return false
	}
	lon, lat := g.Coordinates[0], g.Coordinates[1]
	return lon >= -180 && lon <= 180 && lat >= -90 && lat <= 90
}
