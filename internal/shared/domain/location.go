package shareddomain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

type Location struct {
	latitude       float64
	longitude      float64
	geofenceRadius int
}

var ErrInvalidLocation = customerrors.NewBadRequestError("Invalid location")

// NewLocation validates coordinates in degrees and geofenceRadius in meters.
func NewLocation(latitude, longitude float64, geofenceRadius int) (*Location, error) {
	if !(latitude >= -90 && latitude <= 90) ||
		!(longitude >= -180 && longitude <= 180) ||
		geofenceRadius <= 0 {
		return nil, ErrInvalidLocation
	}

	return &Location{
		latitude:       latitude,
		longitude:      longitude,
		geofenceRadius: geofenceRadius,
	}, nil
}

func (l *Location) Latitude() float64 {
	if l == nil {
		return 0
	}
	return l.latitude
}

func (l *Location) Longitude() float64 {
	if l == nil {
		return 0
	}
	return l.longitude
}

func (l *Location) GeofenceRadius() int {
	if l == nil {
		return 0
	}
	return l.geofenceRadius
}

func (l *Location) IsZero() bool {
	return l == nil || (l.latitude == 0 && l.longitude == 0 && l.geofenceRadius == 0)
}

func (l *Location) Equals(other *Location) bool {
	if l == nil || other == nil {
		return l == other
	}
	return l.latitude == other.latitude &&
		l.longitude == other.longitude &&
		l.geofenceRadius == other.geofenceRadius
}
