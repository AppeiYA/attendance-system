package departmentdomain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const (
	testDepartmentID     = "ode-abc123"
	testDepartmentTenant = "8f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8b"
	testDepartmentName   = "Engineering"
)

func TestNewDepartmentName(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{name: "valid name", value: "Engineering", want: "Engineering"},
		{name: "single character", value: "A", want: "A"},
		{name: "maximum length", value: strings.Repeat("a", 100), want: strings.Repeat("a", 100)},
		{name: "empty name", value: "", wantErr: ErrInvalidDepartmentName},
		{name: "whitespace name", value: " \t ", wantErr: ErrInvalidDepartmentName},
		{name: "too long", value: strings.Repeat("a", 101), wantErr: ErrDepartmentNameTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, err := NewDepartmentName(tt.value)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NewDepartmentName() error = %v, want %v", err, tt.wantErr)
				}
				if name != nil {
					t.Fatalf("NewDepartmentName() = %v, want nil", name)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewDepartmentName() unexpected error = %v", err)
			}
			if name.Value() != tt.want {
				t.Errorf("Value() = %q, want %q", name.Value(), tt.want)
			}
		})
	}
}

func TestDepartmentNameNilValue(t *testing.T) {
	var name *DepartmentName
	if got := name.Value(); got != "" {
		t.Errorf("nil DepartmentName.Value() = %q, want empty string", got)
	}
}

func TestNewDepartment(t *testing.T) {
	name, err := NewDepartmentName(testDepartmentName)
	if err != nil {
		t.Fatalf("NewDepartmentName: %v", err)
	}
	createdAt := time.Date(2025, time.March, 1, 10, 30, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	department, err := NewDepartment(
		testDepartmentID,
		testDepartmentTenant,
		name,
		true,
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("NewDepartment() unexpected error = %v", err)
	}

	if department.id != testDepartmentID {
		t.Errorf("id = %q, want %q", department.id, testDepartmentID)
	}
	if department.tenantID != testDepartmentTenant {
		t.Errorf("tenantID = %q, want %q", department.tenantID, testDepartmentTenant)
	}
	if department.name != name {
		t.Error("name was not stored")
	}
	if !department.isActive {
		t.Error("isActive = false, want true")
	}
	if !department.createdAt.Equal(createdAt) {
		t.Errorf("createdAt = %v, want %v", department.createdAt, createdAt)
	}
	if !department.updatedAt.Equal(updatedAt) {
		t.Errorf("updatedAt = %v, want %v", department.updatedAt, updatedAt)
	}
}

func TestNewDepartmentInactive(t *testing.T) {
	name, err := NewDepartmentName(testDepartmentName)
	if err != nil {
		t.Fatalf("NewDepartmentName: %v", err)
	}

	department, err := NewDepartment(
		testDepartmentID,
		testDepartmentTenant,
		name,
		false,
		time.Now().UTC(),
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("NewDepartment() unexpected error = %v", err)
	}
	if department.isActive {
		t.Error("isActive = true, want false")
	}
}

func TestNewDepartmentValidation(t *testing.T) {
	newName := func(t *testing.T) *DepartmentName {
		t.Helper()
		name, err := NewDepartmentName(testDepartmentName)
		if err != nil {
			t.Fatalf("NewDepartmentName: %v", err)
		}
		return name
	}

	tests := []struct {
		name    string
		id      string
		tenant  string
		dept    func(*testing.T) *DepartmentName
		wantErr error
	}{
		{
			name:    "empty id",
			id:      "",
			tenant:  testDepartmentTenant,
			dept:    newName,
			wantErr: ErrInvalidDepartmentID,
		},
		{
			name:    "id without organization prefix",
			id:      "usr-abc123",
			tenant:  testDepartmentTenant,
			dept:    newName,
			wantErr: ErrInvalidDepartmentID,
		},
		{
			name:    "empty tenant id",
			id:      testDepartmentID,
			tenant:  "",
			dept:    newName,
			wantErr: ErrInvalidTenantID,
		},
		{
			name:    "nil name",
			id:      testDepartmentID,
			tenant:  testDepartmentTenant,
			dept:    func(*testing.T) *DepartmentName { return nil },
			wantErr: ErrDepartmentNameRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now().UTC()
			department, err := NewDepartment(tt.id, tt.tenant, tt.dept(t), true, now, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewDepartment() error = %v, want %v", err, tt.wantErr)
			}
			if department != nil {
				t.Fatalf("NewDepartment() = %v, want nil", department)
			}
		})
	}
}
