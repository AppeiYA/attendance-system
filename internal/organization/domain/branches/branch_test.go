package branchdomain

import (
	"errors"
	"strings"
	"testing"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

const (
	testBranchID       = "obr-abc123"
	testTenantID       = "8f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8b"
	testBranchName     = "Lagos Headquarters"
	testBranchCity     = "Lagos"
	testBranchState    = "Lagos"
	testBranchCountry  = "NG"
	testAddressLine1   = "1 Marina Road"
	testAddressLine2   = "Victoria Island"
	testLatitude       = 6.4550575
	testLongitude      = 3.3845612
	testGeofenceRadius = 100
	testGeofenceMode   = GeofenceModeStrict
	testTimezone       = "Africa/Lagos"
)

func TestNewBranchName(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{name: "valid name", value: "Lagos Headquarters", want: "Lagos Headquarters"},
		{name: "single character", value: "A", want: "A"},
		{name: "maximum length", value: strings.Repeat("a", 200), want: strings.Repeat("a", 200)},
		{name: "empty name", value: "", wantErr: ErrInvalidBranchName},
		{name: "too long", value: strings.Repeat("a", 201), wantErr: ErrBranchNameTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, err := NewBranchName(tt.value)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NewBranchName() error = %v, want %v", err, tt.wantErr)
				}
				if name != nil {
					t.Fatalf("NewBranchName() = %v, want nil", name)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewBranchName() unexpected error = %v", err)
			}
			if name.Value() != tt.want {
				t.Errorf("Value() = %q, want %q", name.Value(), tt.want)
			}
		})
	}
}

func TestBranchNameNilValue(t *testing.T) {
	var name *BranchName
	if got := name.Value(); got != "" {
		t.Errorf("nil BranchName.Value() = %q, want empty string", got)
	}
}

func TestNewBranchAddress(t *testing.T) {
	tests := []struct {
		name    string
		line1   string
		line2   string
		want    string
		wantErr error
	}{
		{name: "both lines", line1: "1 Marina Road", line2: "Victoria Island", want: "1 Marina Road"},
		{name: "line two optional", line1: "1 Marina Road", want: "1 Marina Road"},
		{
			name:  "maximum lengths",
			line1: strings.Repeat("a", 150),
			line2: strings.Repeat("b", 150),
			want:  strings.Repeat("a", 150),
		},
		{name: "empty line one", line1: "", line2: "Victoria Island", wantErr: ErrInvalidBranchAddress},
		{name: "line one too long", line1: strings.Repeat("a", 151), wantErr: ErrBranchAddressTooLong},
		{name: "line two too long", line1: "1 Marina Road", line2: strings.Repeat("b", 151), wantErr: ErrBranchAddressTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			address, err := NewBranchAddress(tt.line1, tt.line2)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NewBranchAddress() error = %v, want %v", err, tt.wantErr)
				}
				if address != nil {
					t.Fatalf("NewBranchAddress() = %v, want nil", address)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewBranchAddress() unexpected error = %v", err)
			}
			if address.Line1() != tt.want {
				t.Errorf("Line1() = %q, want %q", address.Line1(), tt.want)
			}
			if address.Line2() != tt.line2 {
				t.Errorf("Line2() = %q, want %q", address.Line2(), tt.line2)
			}
		})
	}
}

func TestNewBranchCity(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr error
	}{
		{name: "valid city", value: "Lagos"},
		{name: "maximum length", value: strings.Repeat("a", 100)},
		{name: "empty city", value: "", wantErr: ErrInvalidBranchCity},
		{name: "too long", value: strings.Repeat("a", 101), wantErr: ErrBranchCityTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			city, err := NewBranchCity(tt.value)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NewBranchCity() error = %v, want %v", err, tt.wantErr)
				}
				if city != nil {
					t.Fatalf("NewBranchCity() = %v, want nil", city)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewBranchCity() unexpected error = %v", err)
			}
			if city.Value() != tt.value {
				t.Errorf("Value() = %q, want %q", city.Value(), tt.value)
			}
		})
	}

	var nilCity *BranchCity
	if got := nilCity.Value(); got != "" {
		t.Errorf("nil BranchCity.Value() = %q, want empty string", got)
	}
}

func TestNewBranchState(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr error
	}{
		{name: "valid state", value: "Lagos"},
		{name: "maximum length", value: strings.Repeat("a", 50)},
		{name: "empty state", value: "", wantErr: ErrInvalidBranchState},
		{name: "too long", value: strings.Repeat("a", 51), wantErr: ErrBranchStateTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state, err := NewBranchState(tt.value)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NewBranchState() error = %v, want %v", err, tt.wantErr)
				}
				if state != nil {
					t.Fatalf("NewBranchState() = %v, want nil", state)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewBranchState() unexpected error = %v", err)
			}
			if state.Value() != tt.value {
				t.Errorf("Value() = %q, want %q", state.Value(), tt.value)
			}
		})
	}

	var nilState *BranchState
	if got := nilState.Value(); got != "" {
		t.Errorf("nil BranchState.Value() = %q, want empty string", got)
	}
}

type branchArgs struct {
	id           string
	tenantID     string
	name         string
	city         *BranchCity
	state        *BranchState
	country      *shareddomain.Country
	address      *BranchAddress
	location     *shareddomain.Location
	geofenceMode GeofenceMode
	timezone     *shareddomain.Timezone
	isActive     bool
}

func (a branchArgs) newBranch() (*Branch, error) {
	return NewBranch(
		a.id,
		a.tenantID,
		a.name,
		a.city,
		a.state,
		a.country,
		a.address,
		a.location,
		a.geofenceMode,
		a.timezone,
		a.isActive,
	)
}

func validBranchArgs(t *testing.T) branchArgs {
	t.Helper()

	city, err := NewBranchCity(testBranchCity)
	if err != nil {
		t.Fatalf("NewBranchCity: %v", err)
	}
	state, err := NewBranchState(testBranchState)
	if err != nil {
		t.Fatalf("NewBranchState: %v", err)
	}
	country, err := shareddomain.NewCountry(testBranchCountry)
	if err != nil {
		t.Fatalf("NewCountry: %v", err)
	}
	address, err := NewBranchAddress(testAddressLine1, testAddressLine2)
	if err != nil {
		t.Fatalf("NewBranchAddress: %v", err)
	}
	location, err := shareddomain.NewLocation(testLatitude, testLongitude, testGeofenceRadius)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	timezone, err := shareddomain.NewTimezone(testTimezone)
	if err != nil {
		t.Fatalf("NewTimezone: %v", err)
	}

	return branchArgs{
		id:           testBranchID,
		tenantID:     testTenantID,
		name:         testBranchName,
		city:         city,
		state:        state,
		country:      country,
		address:      address,
		location:     location,
		geofenceMode: testGeofenceMode,
		timezone:     timezone,
		isActive:     true,
	}
}

func TestNewBranch(t *testing.T) {
	args := validBranchArgs(t)
	before := time.Now().UTC()

	branch, err := args.newBranch()
	if err != nil {
		t.Fatalf("NewBranch() unexpected error = %v", err)
	}
	after := time.Now().UTC()

	if branch.ID() != args.id {
		t.Errorf("ID() = %q, want %q", branch.ID(), args.id)
	}
	if branch.TenantID() != args.tenantID {
		t.Errorf("TenantID() = %q, want %q", branch.TenantID(), args.tenantID)
	}
	if branch.Name().Value() != args.name {
		t.Errorf("Name() = %q, want %q", branch.Name().Value(), args.name)
	}
	if branch.City().Value() != testBranchCity {
		t.Errorf("City() = %q, want %q", branch.City().Value(), testBranchCity)
	}
	if branch.State().Value() != testBranchState {
		t.Errorf("State() = %q, want %q", branch.State().Value(), testBranchState)
	}
	if !branch.Country().Equals(args.country) {
		t.Errorf("Country() = %q, want %q", branch.Country().Code(), args.country.Code())
	}
	if branch.Address().Line1() != testAddressLine1 || branch.Address().Line2() != testAddressLine2 {
		t.Errorf("Address() = %q, %q", branch.Address().Line1(), branch.Address().Line2())
	}
	if !branch.Location().Equals(args.location) {
		t.Errorf("Location() = %v, want %v", branch.Location(), args.location)
	}
	if branch.GeofenceMode() != args.geofenceMode {
		t.Errorf("GeofenceMode() = %q, want %q", branch.GeofenceMode(), args.geofenceMode)
	}
	if !branch.Timezone().Equals(args.timezone) {
		t.Errorf("Timezone() = %q, want %q", branch.Timezone().Value(), args.timezone.Value())
	}
	if !branch.IsActive() {
		t.Error("IsActive() = false, want true")
	}
	if branch.CreatedAt().IsZero() || branch.UpdatedAt().IsZero() {
		t.Error("timestamps must be set")
	}
	if !branch.CreatedAt().Equal(branch.UpdatedAt()) {
		t.Error("CreatedAt() and UpdatedAt() must match on creation")
	}
	if branch.CreatedAt().Location() != time.UTC {
		t.Errorf("CreatedAt() location = %v, want UTC", branch.CreatedAt().Location())
	}
	if branch.CreatedAt().Before(before) || branch.CreatedAt().After(after) {
		t.Errorf("CreatedAt() = %v, want between %v and %v", branch.CreatedAt(), before, after)
	}
}

func TestNewBranchInactive(t *testing.T) {
	args := validBranchArgs(t)
	args.isActive = false

	branch, err := args.newBranch()
	if err != nil {
		t.Fatalf("NewBranch() unexpected error = %v", err)
	}
	if branch.IsActive() {
		t.Error("IsActive() = true, want false")
	}
}

func TestNewBranchValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*branchArgs)
		wantErr error
	}{
		{
			name:    "empty branch id",
			mutate:  func(a *branchArgs) { a.id = "" },
			wantErr: ErrInvalidBranchID,
		},
		{
			name:    "branch id without organization prefix",
			mutate:  func(a *branchArgs) { a.id = "usr-abc123" },
			wantErr: ErrInvalidBranchID,
		},
		{
			name:    "empty tenant id",
			mutate:  func(a *branchArgs) { a.tenantID = "" },
			wantErr: ErrInvalidTenantID,
		},
		{
			name:    "invalid branch name",
			mutate:  func(a *branchArgs) { a.name = "" },
			wantErr: ErrInvalidBranchName,
		},
		{
			name:    "nil city",
			mutate:  func(a *branchArgs) { a.city = nil },
			wantErr: ErrBranchCityRequired,
		},
		{
			name:    "nil state",
			mutate:  func(a *branchArgs) { a.state = nil },
			wantErr: ErrBranchStateRequired,
		},
		{
			name:    "nil country",
			mutate:  func(a *branchArgs) { a.country = nil },
			wantErr: shareddomain.ErrInvalidCountry,
		},
		{
			name:    "zero country",
			mutate:  func(a *branchArgs) { a.country = &shareddomain.Country{} },
			wantErr: shareddomain.ErrInvalidCountry,
		},
		{
			name:    "nil address",
			mutate:  func(a *branchArgs) { a.address = nil },
			wantErr: ErrBranchAddressRequired,
		},
		{
			name:    "nil location",
			mutate:  func(a *branchArgs) { a.location = nil },
			wantErr: shareddomain.ErrInvalidLocation,
		},
		{
			name:    "zero location",
			mutate:  func(a *branchArgs) { a.location = &shareddomain.Location{} },
			wantErr: shareddomain.ErrInvalidLocation,
		},
		{
			name:    "empty geofence mode",
			mutate:  func(a *branchArgs) { a.geofenceMode = "" },
			wantErr: ErrInvalidGeofenceMode,
		},
		{
			name:    "invalid geofence mode",
			mutate:  func(a *branchArgs) { a.geofenceMode = GeofenceMode("INVALID") },
			wantErr: ErrInvalidGeofenceMode,
		},
		{
			name:    "nil timezone",
			mutate:  func(a *branchArgs) { a.timezone = nil },
			wantErr: shareddomain.ErrInvalidTimezone,
		},
		{
			name:    "zero timezone",
			mutate:  func(a *branchArgs) { a.timezone = &shareddomain.Timezone{} },
			wantErr: shareddomain.ErrInvalidTimezone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := validBranchArgs(t)
			tt.mutate(&args)

			branch, err := args.newBranch()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewBranch() error = %v, want %v", err, tt.wantErr)
			}
			if branch != nil {
				t.Fatalf("NewBranch() = %v, want nil", branch)
			}
		})
	}
}

func TestReconstituteBranch(t *testing.T) {
	createdAt := time.Date(2025, time.March, 1, 10, 30, 0, 0, time.FixedZone("WAT", 3600))
	updatedAt := createdAt.Add(2 * time.Hour)

	branch, err := ReconstituteBranch(
		testBranchID,
		testTenantID,
		testBranchName,
		testBranchCity,
		testBranchState,
		testBranchCountry,
		testAddressLine1,
		testAddressLine2,
		testLatitude,
		testLongitude,
		testGeofenceRadius,
		string(GeofenceModeFlexible),
		testTimezone,
		false,
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("ReconstituteBranch() unexpected error = %v", err)
	}

	if branch.ID() != testBranchID {
		t.Errorf("ID() = %q, want %q", branch.ID(), testBranchID)
	}
	if branch.TenantID() != testTenantID {
		t.Errorf("TenantID() = %q, want %q", branch.TenantID(), testTenantID)
	}
	if branch.Name().Value() != testBranchName {
		t.Errorf("Name() = %q, want %q", branch.Name().Value(), testBranchName)
	}
	if branch.City().Value() != testBranchCity {
		t.Errorf("City() = %q, want %q", branch.City().Value(), testBranchCity)
	}
	if branch.State().Value() != testBranchState {
		t.Errorf("State() = %q, want %q", branch.State().Value(), testBranchState)
	}
	if branch.Country().Code() != testBranchCountry {
		t.Errorf("Country() = %q, want %q", branch.Country().Code(), testBranchCountry)
	}
	if branch.Address().Line1() != testAddressLine1 || branch.Address().Line2() != testAddressLine2 {
		t.Errorf("Address() = %q, %q", branch.Address().Line1(), branch.Address().Line2())
	}
	if branch.Location().Latitude() != testLatitude ||
		branch.Location().Longitude() != testLongitude ||
		branch.Location().GeofenceRadius() != testGeofenceRadius {
		t.Errorf("Location() = %v, want latitude %v, longitude %v, radius %v",
			branch.Location(), testLatitude, testLongitude, testGeofenceRadius)
	}
	if branch.GeofenceMode() != GeofenceModeFlexible {
		t.Errorf("GeofenceMode() = %q, want %q", branch.GeofenceMode(), GeofenceModeFlexible)
	}
	if branch.Timezone().Value() != testTimezone {
		t.Errorf("Timezone() = %q, want %q", branch.Timezone().Value(), testTimezone)
	}
	if branch.IsActive() {
		t.Error("IsActive() = true, want false")
	}
	if !branch.CreatedAt().Equal(createdAt) || branch.CreatedAt().Location() != time.UTC {
		t.Errorf("CreatedAt() = %v, want %v in UTC", branch.CreatedAt(), createdAt.UTC())
	}
	if !branch.UpdatedAt().Equal(updatedAt) || branch.UpdatedAt().Location() != time.UTC {
		t.Errorf("UpdatedAt() = %v, want %v in UTC", branch.UpdatedAt(), updatedAt.UTC())
	}
}

func TestReconstituteBranchValidation(t *testing.T) {
	createdAt := time.Date(2025, time.March, 1, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	newArgs := func() []any {
		return []any{
			testBranchID,
			testTenantID,
			testBranchName,
			testBranchCity,
			testBranchState,
			testBranchCountry,
			testAddressLine1,
			testAddressLine2,
			testLatitude,
			testLongitude,
			testGeofenceRadius,
			string(testGeofenceMode),
			testTimezone,
			true,
			createdAt,
			updatedAt,
		}
	}

	tests := []struct {
		name    string
		mutate  func([]any)
		wantErr error
	}{
		{name: "empty id", mutate: func(a []any) { a[0] = "" }, wantErr: ErrInvalidBranchID},
		{name: "id without organization prefix", mutate: func(a []any) { a[0] = "usr-abc123" }, wantErr: ErrInvalidBranchID},
		{name: "empty tenant id", mutate: func(a []any) { a[1] = "" }, wantErr: ErrInvalidTenantID},
		{name: "empty name", mutate: func(a []any) { a[2] = "" }, wantErr: ErrInvalidBranchName},
		{name: "empty city", mutate: func(a []any) { a[3] = "" }, wantErr: ErrInvalidBranchCity},
		{name: "empty state", mutate: func(a []any) { a[4] = "" }, wantErr: ErrInvalidBranchState},
		{name: "invalid country", mutate: func(a []any) { a[5] = "ZZ" }, wantErr: shareddomain.ErrInvalidCountry},
		{name: "empty address", mutate: func(a []any) { a[6] = "" }, wantErr: ErrInvalidBranchAddress},
		{name: "invalid latitude", mutate: func(a []any) { a[8] = 90.01 }, wantErr: shareddomain.ErrInvalidLocation},
		{name: "invalid longitude", mutate: func(a []any) { a[9] = -180.01 }, wantErr: shareddomain.ErrInvalidLocation},
		{name: "zero geofence radius", mutate: func(a []any) { a[10] = 0 }, wantErr: shareddomain.ErrInvalidLocation},
		{name: "empty geofence mode", mutate: func(a []any) { a[11] = "" }, wantErr: ErrInvalidGeofenceMode},
		{name: "invalid geofence mode", mutate: func(a []any) { a[11] = "strict" }, wantErr: ErrInvalidGeofenceMode},
		{name: "invalid timezone", mutate: func(a []any) { a[12] = "Mars/Olympus_Mons" }, wantErr: shareddomain.ErrInvalidTimezone},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := newArgs()
			tt.mutate(args)

			branch, err := ReconstituteBranch(
				args[0].(string),
				args[1].(string),
				args[2].(string),
				args[3].(string),
				args[4].(string),
				args[5].(string),
				args[6].(string),
				args[7].(string),
				args[8].(float64),
				args[9].(float64),
				args[10].(int),
				args[11].(string),
				args[12].(string),
				args[13].(bool),
				args[14].(time.Time),
				args[15].(time.Time),
			)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ReconstituteBranch() error = %v, want %v", err, tt.wantErr)
			}
			if branch != nil {
				t.Fatalf("ReconstituteBranch() = %v, want nil", branch)
			}
		})
	}
}

func TestGeofenceMode(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    GeofenceMode
		wantErr error
	}{
		{name: "strict", input: "STRICT", want: GeofenceModeStrict},
		{name: "flexible", input: "FLEXIBLE", want: GeofenceModeFlexible},
		{name: "empty", input: "", wantErr: ErrInvalidGeofenceMode},
		{name: "lowercase", input: "strict", wantErr: ErrInvalidGeofenceMode},
		{name: "unknown", input: "NONE", wantErr: ErrInvalidGeofenceMode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseGeofenceMode(tt.input)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("ParseGeofenceMode(%q) error = %v, want %v", tt.input, err, tt.wantErr)
				}
				if got != "" {
					t.Fatalf("ParseGeofenceMode(%q) = %q, want empty", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseGeofenceMode(%q) unexpected error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ParseGeofenceMode(%q) = %q, want %q", tt.input, got, tt.want)
			}
			if !got.IsValid() {
				t.Errorf("%q.IsValid() = false, want true", got)
			}
			if got.String() != tt.input {
				t.Errorf("%q.String() = %q, want %q", got, got.String(), tt.input)
			}
		})
	}
}
