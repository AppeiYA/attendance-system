package branchdomain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

type GeofenceMode string

const (
	GeofenceModeStrict   GeofenceMode = "STRICT"
	GeofenceModeFlexible GeofenceMode = "FLEXIBLE"
)

var ErrInvalidGeofenceMode = customerrors.NewBadRequestError("invalid geofence mode")

func (g GeofenceMode) IsValid() bool {
	switch g {
	case GeofenceModeStrict, GeofenceModeFlexible:
		return true
	}
	return false
}
func (g GeofenceMode) String() string {
	return string(g)
}

func ParseGeofenceMode(value string) (GeofenceMode, error) {
	mode := GeofenceMode(value)

	switch mode {
	case GeofenceModeStrict, GeofenceModeFlexible:
		return mode, nil
	default:
		return "", ErrInvalidGeofenceMode
	}
}
