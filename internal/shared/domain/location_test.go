package shareddomain

import (
	"math"
	"testing"
)

func TestNewLocation(t *testing.T) {
	tests := []struct {
		name           string
		latitude       float64
		longitude      float64
		geofenceRadius int
		wantErr        bool
	}{
		{name: "valid location", latitude: 6.5244, longitude: 3.3792, geofenceRadius: 100},
		{name: "coordinate boundaries", latitude: -90, longitude: 180, geofenceRadius: 1},
		{name: "zero coordinates", latitude: 0, longitude: 0, geofenceRadius: 10},
		{name: "latitude below range", latitude: -90.01, longitude: 0, geofenceRadius: 10, wantErr: true},
		{name: "latitude above range", latitude: 90.01, longitude: 0, geofenceRadius: 10, wantErr: true},
		{name: "longitude below range", latitude: 0, longitude: -180.01, geofenceRadius: 10, wantErr: true},
		{name: "longitude above range", latitude: 0, longitude: 180.01, geofenceRadius: 10, wantErr: true},
		{name: "NaN latitude", latitude: math.NaN(), longitude: 0, geofenceRadius: 10, wantErr: true},
		{name: "zero radius", latitude: 0, longitude: 0, geofenceRadius: 0, wantErr: true},
		{name: "negative radius", latitude: 0, longitude: 0, geofenceRadius: -1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			location, err := NewLocation(tt.latitude, tt.longitude, tt.geofenceRadius)
			if tt.wantErr {
				if err != ErrInvalidLocation {
					t.Errorf("NewLocation() error = %v, want %v", err, ErrInvalidLocation)
				}
				if location != nil {
					t.Errorf("NewLocation() = %v, want nil", location)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewLocation() unexpected error = %v", err)
			}
			if location.Latitude() != tt.latitude {
				t.Errorf("Latitude() = %v, want %v", location.Latitude(), tt.latitude)
			}
			if location.Longitude() != tt.longitude {
				t.Errorf("Longitude() = %v, want %v", location.Longitude(), tt.longitude)
			}
			if location.GeofenceRadius() != tt.geofenceRadius {
				t.Errorf("GeofenceRadius() = %v, want %v", location.GeofenceRadius(), tt.geofenceRadius)
			}
		})
	}
}

func TestLocationIsZeroAndEquals(t *testing.T) {
	location, err := NewLocation(6.5244, 3.3792, 100)
	if err != nil {
		t.Fatalf("NewLocation() unexpected error = %v", err)
	}
	equivalent, err := NewLocation(6.5244, 3.3792, 100)
	if err != nil {
		t.Fatalf("NewLocation() unexpected error = %v", err)
	}
	different, err := NewLocation(6.5244, 3.3792, 200)
	if err != nil {
		t.Fatalf("NewLocation() unexpected error = %v", err)
	}

	if location.IsZero() || !(&Location{}).IsZero() {
		t.Error("Location.IsZero() returned an unexpected result")
	}
	if !location.Equals(equivalent) || location.Equals(different) || !location.Equals(location) {
		t.Error("Location.Equals() returned an unexpected result")
	}

	var nilLocation *Location
	if !nilLocation.IsZero() || nilLocation.Equals(location) || !nilLocation.Equals(nil) {
		t.Error("nil Location methods returned an unexpected result")
	}
}
