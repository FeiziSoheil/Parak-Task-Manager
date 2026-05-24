package repository

import "testing"

func TestCoordsFromGroup(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		lat, lng  float64
		wantLat   float64
		wantLng   float64
		wantValid bool
	}{
		{"valid tehran", 35.6892, 51.389, 35.6892, 51.389, true},
		{"valid qazvin", 36.2753, 49.7460, 36.2753, 49.7460, true},
		{"zero pair", 0, 0, 0, 0, false},
		{"out of range lat", 95, 50, 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lat, lng := coordsFromGroup(tt.lat, tt.lng)
			valid := validCoordinatePair(lat, lng)
			if valid != tt.wantValid {
				t.Fatalf("valid=%v want %v", valid, tt.wantValid)
			}
			if lat != tt.wantLat || lng != tt.wantLng {
				t.Fatalf("got (%v,%v) want (%v,%v)", lat, lng, tt.wantLat, tt.wantLng)
			}
		})
	}
}
