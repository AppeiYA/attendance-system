package branchdomain

import (
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidBranchID        = customerrors.NewBadRequestError("Invalid branch ID")
	ErrInvalidTenantID        = customerrors.NewBadRequestError("Invalid tenant ID")
	ErrBranchAddressRequired  = customerrors.NewBadRequestError("Branch address is required")
	ErrBranchCityRequired     = customerrors.NewBadRequestError("Branch city is required")
	ErrBranchStateRequired    = customerrors.NewBadRequestError("Branch state is required")
	ErrBranchCountryRequired  = customerrors.NewBadRequestError("Branch country is required")
	ErrBranchLocationRequired = customerrors.NewBadRequestError("Branch location is required")
	ErrBranchTimezoneRequired = customerrors.NewBadRequestError("Branch timezone is required")
)

type Branch struct {
	id           string
	tenantID     string
	name         *BranchName
	address      *BranchAddress
	city         *BranchCity
	state        *BranchState
	country      *shareddomain.Country
	location     *shareddomain.Location
	geofenceMode GeofenceMode
	timezone     *shareddomain.Timezone
	isActive     bool
	createdAt    time.Time
	updatedAt    time.Time
}

func NewBranch(id, tenantID, name string, city *BranchCity, state *BranchState, country *shareddomain.Country, address *BranchAddress, location *shareddomain.Location, geofenceMode GeofenceMode, timezone *shareddomain.Timezone, isActive bool) (*Branch, error) {
	if id == "" || !strings.HasPrefix(id, shareddomain.OrganizationBranchIDPrefix) {
		return nil, ErrInvalidBranchID
	}

	if tenantID == "" {
		return nil, ErrInvalidTenantID
	}

	branchName, err := NewBranchName(name)
	if err != nil {
		return nil, err
	}

	if city == nil {
		return nil, ErrBranchCityRequired
	}

	if state == nil {
		return nil, ErrBranchStateRequired
	}

	if country == nil || country.IsZero() {
		return nil, shareddomain.ErrInvalidCountry
	}

	if address == nil {
		return nil, ErrBranchAddressRequired
	}

	if location == nil || location.IsZero() {
		return nil, shareddomain.ErrInvalidLocation
	}

	if !geofenceMode.IsValid() {
		return nil, ErrInvalidGeofenceMode
	}

	if timezone == nil || timezone.IsZero() {
		return nil, shareddomain.ErrInvalidTimezone
	}

	now := time.Now().UTC()

	return &Branch{
		id:           id,
		tenantID:     tenantID,
		name:         branchName,
		address:      address,
		city:         city,
		state:        state,
		country:      country,
		location:     location,
		geofenceMode: geofenceMode,
		timezone:     timezone,
		isActive:     isActive,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

// ReconstituteBranch rebuilds a branch from persisted columns. It validates
// every stored value so a corrupted row cannot enter the domain unnoticed.
func ReconstituteBranch(id, tenantID, name, city, state, countryCode, addressLine1, addressLine2 string, latitude, longitude float64, geofenceRadius int, geofenceMode, timezone string, isActive bool, createdAt, updatedAt time.Time) (*Branch, error) {
	if id == "" || !strings.HasPrefix(id, shareddomain.OrganizationBranchIDPrefix) {
		return nil, ErrInvalidBranchID
	}

	if tenantID == "" {
		return nil, ErrInvalidTenantID
	}

	branchName, err := NewBranchName(name)
	if err != nil {
		return nil, err
	}

	branchCity, err := NewBranchCity(city)
	if err != nil {
		return nil, err
	}

	branchState, err := NewBranchState(state)
	if err != nil {
		return nil, err
	}

	country, err := shareddomain.NewCountry(countryCode)
	if err != nil {
		return nil, err
	}

	address, err := NewBranchAddress(addressLine1, addressLine2)
	if err != nil {
		return nil, err
	}

	location, err := shareddomain.NewLocation(latitude, longitude, geofenceRadius)
	if err != nil {
		return nil, err
	}

	parsedGeofenceMode, err := ParseGeofenceMode(geofenceMode)
	if err != nil {
		return nil, err
	}

	branchTimezone, err := shareddomain.NewTimezone(timezone)
	if err != nil {
		return nil, err
	}

	return &Branch{
		id:           id,
		tenantID:     tenantID,
		name:         branchName,
		address:      address,
		city:         branchCity,
		state:        branchState,
		country:      country,
		location:     location,
		geofenceMode: parsedGeofenceMode,
		timezone:     branchTimezone,
		isActive:     isActive,
		createdAt:    createdAt.UTC(),
		updatedAt:    updatedAt.UTC(),
	}, nil
}

func (b *Branch) ID() string {
	return b.id
}

func (b *Branch) TenantID() string {
	return b.tenantID
}

func (b *Branch) Name() *BranchName {
	return b.name
}

func (b *Branch) Address() *BranchAddress {
	return b.address
}

func (b *Branch) City() *BranchCity {
	return b.city
}

func (b *Branch) State() *BranchState {
	return b.state
}

func (b *Branch) Country() *shareddomain.Country {
	return b.country
}

func (b *Branch) Location() *shareddomain.Location {
	return b.location
}

func (b *Branch) GeofenceMode() GeofenceMode {
	return b.geofenceMode
}

func (b *Branch) Timezone() *shareddomain.Timezone {
	return b.timezone
}

func (b *Branch) IsActive() bool {
	return b.isActive
}

func (b *Branch) CreatedAt() time.Time {
	return b.createdAt
}

func (b *Branch) UpdatedAt() time.Time {
	return b.updatedAt
}
