package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const (
	testEmployeeID   = "emp-abc123"
	testTenantID     = "8f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8b"
	testMembershipID = "mem-abc123"
	testBranchID     = "obr-abc123"
	testDepartmentID = "ode-abc123"
	testManagerID    = "emp-mgr999"
	testEmployeeCode = "EMP-001"
	testJobTitle     = "Software Engineer"
)

func TestNewEmployeeCode(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{name: "valid uppercase code", value: "EMP-001", want: "EMP-001"},
		{name: "trimmed and uppercased", value: "  emp-042  ", want: "EMP-042"},
		{name: "minimum length", value: "A12", want: "A12"},
		{name: "maximum length", value: strings.Repeat("A", 20), want: strings.Repeat("A", 20)},
		{name: "empty", value: "", wantErr: ErrEmptyEmployeeCode},
		{name: "whitespace only", value: "   \t ", wantErr: ErrEmptyEmployeeCode},
		{name: "too short", value: "A1", wantErr: ErrEmployeeCodeTooShort},
		{name: "too long", value: strings.Repeat("A", 21), wantErr: ErrInvalidEmployeeCode},
		{name: "leading hyphen", value: "-EMP01", wantErr: ErrInvalidEmployeeCode},
		{name: "invalid characters", value: "EMP_001", wantErr: ErrInvalidEmployeeCode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := NewEmployeeCode(tt.value)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NewEmployeeCode() error = %v, want %v", err, tt.wantErr)
				}
				if code != nil {
					t.Fatalf("NewEmployeeCode() = %v, want nil", code)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewEmployeeCode() unexpected error = %v", err)
			}
			if code.Value() != tt.want {
				t.Errorf("Value() = %q, want %q", code.Value(), tt.want)
			}
			if code.IsZero() {
				t.Error("IsZero() = true, want false")
			}
		})
	}

	var nilCode *EmployeeCode
	if nilCode.Value() != "" || !nilCode.IsZero() {
		t.Error("nil EmployeeCode must return empty value and IsZero=true")
	}

	codeA, _ := NewEmployeeCode("EMP-001")
	codeB, _ := NewEmployeeCode("emp-001")
	codeC, _ := NewEmployeeCode("EMP-002")
	if !codeA.Equals(codeB) || codeA.Equals(codeC) || codeA.Equals(nil) || !nilCode.Equals(nil) {
		t.Error("EmployeeCode.Equals() returned unexpected result")
	}
}

func TestNewJobTitle(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{name: "valid title", value: "Software Engineer", want: "Software Engineer"},
		{name: "trimmed title", value: "  Product Manager  ", want: "Product Manager"},
		{name: "maximum length", value: strings.Repeat("a", 100), want: strings.Repeat("a", 100)},
		{name: "empty title", value: "", wantErr: ErrInvalidJobTitle},
		{name: "whitespace title", value: " \t\n ", wantErr: ErrInvalidJobTitle},
		{name: "too long", value: strings.Repeat("a", 101), wantErr: ErrInvalidJobTitle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, err := NewJobTitle(tt.value)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NewJobTitle() error = %v, want %v", err, tt.wantErr)
				}
				if title != nil {
					t.Fatalf("NewJobTitle() = %v, want nil", title)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewJobTitle() unexpected error = %v", err)
			}
			if title.Value() != tt.want {
				t.Errorf("Value() = %q, want %q", title.Value(), tt.want)
			}
			if title.IsZero() {
				t.Error("IsZero() = true, want false")
			}
		})
	}

	var nilTitle *JobTitle
	if nilTitle.Value() != "" || !nilTitle.IsZero() {
		t.Error("nil JobTitle must return empty value and IsZero=true")
	}
	titleA, _ := NewJobTitle("Software Engineer")
	titleB, _ := NewJobTitle("  Software Engineer  ")
	titleC, _ := NewJobTitle("Product Manager")
	if !titleA.Equals(titleB) || titleA.Equals(titleC) || titleA.Equals(nil) || !nilTitle.Equals(nil) {
		t.Error("JobTitle.Equals() returned unexpected result")
	}
}

func TestEmployeeEnums(t *testing.T) {
	for _, raw := range []string{"FULL_TIME", "PART_TIME", "CONTRACT", "INTERN"} {
		et, err := ParseEmploymentType(raw)
		if err != nil || !et.IsValid() || et.String() != raw {
			t.Fatalf("ParseEmploymentType(%q) = (%q, %v)", raw, et, err)
		}
	}
	if _, err := ParseEmploymentType("FREELANCE"); !errors.Is(err, ErrInvalidEmploymentType) {
		t.Fatalf("ParseEmploymentType invalid error = %v, want %v", err, ErrInvalidEmploymentType)
	}

	for _, raw := range []string{"OFFICE", "REMOTE", "HYBRID", "FIELD"} {
		wm, err := ParseWorkMode(raw)
		if err != nil || !wm.IsValid() || wm.String() != raw {
			t.Fatalf("ParseWorkMode(%q) = (%q, %v)", raw, wm, err)
		}
	}
	if _, err := ParseWorkMode("ONSITE"); !errors.Is(err, ErrInvalidWorkMode) {
		t.Fatalf("ParseWorkMode invalid error = %v, want %v", err, ErrInvalidWorkMode)
	}

	for _, raw := range []string{"INVITED", "ACTIVE", "ON_LEAVE", "SUSPENDED", "DEACTIVATED"} {
		st, err := ParseEmployeeStatus(raw)
		if err != nil || !st.IsValid() || st.String() != raw {
			t.Fatalf("ParseEmployeeStatus(%q) = (%q, %v)", raw, st, err)
		}
	}
	if _, err := ParseEmployeeStatus("TERMINATED"); !errors.Is(err, ErrInvalidEmployeeStatus) {
		t.Fatalf("ParseEmployeeStatus invalid error = %v, want %v", err, ErrInvalidEmployeeStatus)
	}
}

func TestEmployeeStatusCanTransitionTo(t *testing.T) {
	tests := []struct {
		from EmployeeStatus
		to   EmployeeStatus
		want bool
	}{
		{EmployeeStatusInvited, EmployeeStatusActive, true},
		{EmployeeStatusInvited, EmployeeStatusDeactivated, true},
		{EmployeeStatusInvited, EmployeeStatusSuspended, false},
		{EmployeeStatusInvited, EmployeeStatusOnLeave, false},
		{EmployeeStatusActive, EmployeeStatusOnLeave, true},
		{EmployeeStatusActive, EmployeeStatusSuspended, true},
		{EmployeeStatusActive, EmployeeStatusDeactivated, true},
		{EmployeeStatusOnLeave, EmployeeStatusActive, true},
		{EmployeeStatusOnLeave, EmployeeStatusDeactivated, true},
		{EmployeeStatusOnLeave, EmployeeStatusSuspended, false},
		{EmployeeStatusSuspended, EmployeeStatusActive, true},
		{EmployeeStatusSuspended, EmployeeStatusDeactivated, true},
		{EmployeeStatusSuspended, EmployeeStatusOnLeave, false},
		{EmployeeStatusDeactivated, EmployeeStatusDeactivated, true},
		{EmployeeStatusDeactivated, EmployeeStatusActive, false},
		{EmployeeStatusDeactivated, EmployeeStatusInvited, false},
		{EmployeeStatus("UNKNOWN"), EmployeeStatusActive, false},
		{EmployeeStatusActive, EmployeeStatus("UNKNOWN"), false},
	}

	for _, tt := range tests {
		if got := tt.from.CanTransitionTo(tt.to); got != tt.want {
			t.Errorf("%s.CanTransitionTo(%s) = %v, want %v", tt.from, tt.to, got, tt.want)
		}
	}
}

func TestInvitationStatusIsValid(t *testing.T) {
	validStatuses := []InvitationStatus{
		InvitationStatusPending,
		InvitationStatusDelivered,
		InvitationStatusFailed,
		InvitationStatusAccepted,
		InvitationStatusRevoked,
		InvitationStatusExpired,
	}
	for _, status := range validStatuses {
		if !status.IsValid() {
			t.Errorf("%q.IsValid() = false, want true", status)
		}
	}

	invalidStatuses := []InvitationStatus{"", "pending", "UNKNOWN"}
	for _, status := range invalidStatuses {
		if status.IsValid() {
			t.Errorf("%q.IsValid() = true, want false", status)
		}
	}
}

type employeeArgs struct {
	id                  string
	tenantID            string
	membershipID        string
	branchID            string
	departmentID        string
	managerID           string
	employeeCode        *EmployeeCode
	jobTitle            *JobTitle
	employmentType      EmploymentType
	employmentStartDate time.Time
	workMode            WorkMode
	status              EmployeeStatus
}

func validEmployeeArgs(t *testing.T) employeeArgs {
	t.Helper()

	code, err := NewEmployeeCode(testEmployeeCode)
	if err != nil {
		t.Fatalf("NewEmployeeCode: %v", err)
	}
	title, err := NewJobTitle(testJobTitle)
	if err != nil {
		t.Fatalf("NewJobTitle: %v", err)
	}

	return employeeArgs{
		id:                  testEmployeeID,
		tenantID:            testTenantID,
		membershipID:        testMembershipID,
		branchID:            testBranchID,
		departmentID:        testDepartmentID,
		managerID:           testManagerID,
		employeeCode:        code,
		jobTitle:            title,
		employmentType:      EmploymentTypeFullTime,
		employmentStartDate: time.Now().UTC().Add(24 * time.Hour),
		workMode:            WorkModeHybrid,
		status:              EmployeeStatusInvited,
	}
}

func (a employeeArgs) newEmployee() (*Employee, error) {
	return NewEmployee(
		a.id,
		a.tenantID,
		a.membershipID,
		a.branchID,
		a.departmentID,
		a.managerID,
		a.employeeCode,
		a.jobTitle,
		a.employmentType,
		a.employmentStartDate,
		a.workMode,
		a.status,
	)
}

func TestNewEmployee(t *testing.T) {
	args := validEmployeeArgs(t)
	before := time.Now().UTC()

	employee, err := args.newEmployee()
	if err != nil {
		t.Fatalf("NewEmployee() unexpected error = %v", err)
	}
	after := time.Now().UTC()

	if employee.ID() != args.id {
		t.Errorf("ID() = %q, want %q", employee.ID(), args.id)
	}
	if employee.TenantID() != args.tenantID {
		t.Errorf("TenantID() = %q, want %q", employee.TenantID(), args.tenantID)
	}
	if employee.MembershipID() != args.membershipID {
		t.Errorf("MembershipID() = %q, want %q", employee.MembershipID(), args.membershipID)
	}
	if employee.BranchID() != args.branchID {
		t.Errorf("BranchID() = %q, want %q", employee.BranchID(), args.branchID)
	}
	if employee.DepartmentID() != args.departmentID {
		t.Errorf("DepartmentID() = %q, want %q", employee.DepartmentID(), args.departmentID)
	}
	if employee.ManagerID() != args.managerID {
		t.Errorf("ManagerID() = %q, want %q", employee.ManagerID(), args.managerID)
	}
	if !employee.EmployeeCode().Equals(args.employeeCode) {
		t.Errorf("EmployeeCode() = %q, want %q", employee.EmployeeCode().Value(), args.employeeCode.Value())
	}
	if employee.JobTitle().Value() != testJobTitle {
		t.Errorf("JobTitle() = %q, want %q", employee.JobTitle().Value(), testJobTitle)
	}
	if employee.EmploymentType() != args.employmentType {
		t.Errorf("EmploymentType() = %q, want %q", employee.EmploymentType(), args.employmentType)
	}
	if !employee.EmploymentStartDate().Equal(args.employmentStartDate) || employee.EmploymentStartDate().Location() != time.UTC {
		t.Errorf("EmploymentStartDate() = %v, want %v in UTC", employee.EmploymentStartDate(), args.employmentStartDate.UTC())
	}
	if employee.WorkMode() != args.workMode {
		t.Errorf("WorkMode() = %q, want %q", employee.WorkMode(), args.workMode)
	}
	if employee.Status() != EmployeeStatusInvited {
		t.Errorf("Status() = %q, want %q", employee.Status(), EmployeeStatusInvited)
	}
	if employee.IsActive() {
		t.Error("IsActive() = true for INVITED employee, want false")
	}
	if employee.CreatedAt().Before(before) || employee.CreatedAt().After(after) {
		t.Errorf("CreatedAt() = %v, want between %v and %v", employee.CreatedAt(), before, after)
	}
	if !employee.CreatedAt().Equal(employee.UpdatedAt()) {
		t.Error("CreatedAt() and UpdatedAt() must match on creation")
	}
}

func TestNewEmployeeOptionalAssignmentsEmpty(t *testing.T) {
	args := validEmployeeArgs(t)
	args.branchID = ""
	args.departmentID = ""
	args.managerID = ""
	args.workMode = WorkModeRemote
	args.status = EmployeeStatusActive

	employee, err := args.newEmployee()
	if err != nil {
		t.Fatalf("NewEmployee() unexpected error = %v", err)
	}
	if employee.BranchID() != "" || employee.DepartmentID() != "" || employee.ManagerID() != "" {
		t.Error("optional IDs should remain empty")
	}
	if !employee.IsActive() {
		t.Error("IsActive() = false, want true")
	}
}

func TestNewEmployeeValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*employeeArgs)
		wantErr error
	}{
		{name: "empty employee id", mutate: func(a *employeeArgs) { a.id = "" }, wantErr: ErrInvalidEmployeeID},
		{name: "wrong employee id prefix", mutate: func(a *employeeArgs) { a.id = "usr-123" }, wantErr: ErrInvalidEmployeeID},
		{name: "bare employee prefix", mutate: func(a *employeeArgs) { a.id = "emp" }, wantErr: ErrInvalidEmployeeID},
		{name: "empty tenant id", mutate: func(a *employeeArgs) { a.tenantID = "  " }, wantErr: ErrTenantIDCannotBeEmpty},
		{name: "empty membership id", mutate: func(a *employeeArgs) { a.membershipID = "" }, wantErr: ErrInvalidMembershipID},
		{name: "wrong membership prefix", mutate: func(a *employeeArgs) { a.membershipID = "usr-123" }, wantErr: ErrInvalidMembershipID},
		{name: "invalid branch id", mutate: func(a *employeeArgs) { a.branchID = "bad-123" }, wantErr: ErrInvalidBranchID},
		{name: "invalid department id", mutate: func(a *employeeArgs) { a.departmentID = "bad-123" }, wantErr: ErrInvalidDepartmentID},
		{name: "invalid manager id", mutate: func(a *employeeArgs) { a.managerID = "usr-123" }, wantErr: ErrInvalidManagerID},
		{name: "self manager", mutate: func(a *employeeArgs) { a.managerID = testEmployeeID }, wantErr: ErrEmployeeCannotManageSelf},
		{name: "nil employee code", mutate: func(a *employeeArgs) { a.employeeCode = nil }, wantErr: ErrEmptyEmployeeCode},
		{name: "zero employee code", mutate: func(a *employeeArgs) { a.employeeCode = &EmployeeCode{} }, wantErr: ErrEmptyEmployeeCode},
		{name: "nil job title", mutate: func(a *employeeArgs) { a.jobTitle = nil }, wantErr: ErrInvalidJobTitle},
		{name: "zero job title", mutate: func(a *employeeArgs) { a.jobTitle = &JobTitle{} }, wantErr: ErrInvalidJobTitle},
		{name: "invalid employment type", mutate: func(a *employeeArgs) { a.employmentType = "GIG" }, wantErr: ErrInvalidEmploymentType},
		{name: "zero start date", mutate: func(a *employeeArgs) { a.employmentStartDate = time.Time{} }, wantErr: ErrInvalidEmploymentStartDate},
		{name: "past start date", mutate: func(a *employeeArgs) { a.employmentStartDate = time.Now().Add(-time.Hour) }, wantErr: ErrEmploymentStartDateNotFuture},
		{name: "invalid work mode", mutate: func(a *employeeArgs) { a.workMode = "SPACE" }, wantErr: ErrInvalidWorkMode},
		{name: "invalid status", mutate: func(a *employeeArgs) { a.status = "ARCHIVED" }, wantErr: ErrInvalidEmployeeStatus},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := validEmployeeArgs(t)
			tt.mutate(&args)

			employee, err := args.newEmployee()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewEmployee() error = %v, want %v", err, tt.wantErr)
			}
			if employee != nil {
				t.Fatalf("NewEmployee() = %v, want nil", employee)
			}
		})
	}
}

func TestReconstituteEmployee(t *testing.T) {
	startDate := time.Date(2025, time.February, 1, 8, 0, 0, 0, time.FixedZone("WAT", 3600))
	createdAt := startDate.Add(-24 * time.Hour)
	updatedAt := createdAt.Add(2 * time.Hour)

	employee, err := ReconstituteEmployee(
		testEmployeeID,
		testTenantID,
		testMembershipID,
		testBranchID,
		testDepartmentID,
		testManagerID,
		"emp-007",
		"Senior Engineer",
		"CONTRACT",
		startDate,
		"FIELD",
		"ACTIVE",
		createdAt,
		updatedAt,
	)
	if err != nil {
		t.Fatalf("ReconstituteEmployee() unexpected error = %v", err)
	}

	if employee.EmployeeCode().Value() != "EMP-007" {
		t.Errorf("EmployeeCode() = %q, want EMP-007", employee.EmployeeCode().Value())
	}
	if employee.JobTitle().Value() != "Senior Engineer" {
		t.Errorf("JobTitle() = %q, want Senior Engineer", employee.JobTitle().Value())
	}
	if employee.EmploymentType() != EmploymentTypeContract {
		t.Errorf("EmploymentType() = %q, want CONTRACT", employee.EmploymentType())
	}
	if employee.WorkMode() != WorkModeField {
		t.Errorf("WorkMode() = %q, want FIELD", employee.WorkMode())
	}
	if employee.Status() != EmployeeStatusActive || !employee.IsActive() {
		t.Errorf("Status() = %q, IsActive = %v", employee.Status(), employee.IsActive())
	}
	if !employee.CreatedAt().Equal(createdAt) || employee.CreatedAt().Location() != time.UTC {
		t.Errorf("CreatedAt() = %v, want %v in UTC", employee.CreatedAt(), createdAt.UTC())
	}
	if !employee.UpdatedAt().Equal(updatedAt) || employee.UpdatedAt().Location() != time.UTC {
		t.Errorf("UpdatedAt() = %v, want %v in UTC", employee.UpdatedAt(), updatedAt.UTC())
	}
}

func TestReconstituteEmployeeValidation(t *testing.T) {
	startDate := time.Date(2025, time.February, 1, 8, 0, 0, 0, time.UTC)
	createdAt := startDate.Add(-time.Hour)
	updatedAt := startDate

	newArgs := func() []any {
		return []any{
			testEmployeeID,
			testTenantID,
			testMembershipID,
			testBranchID,
			testDepartmentID,
			testManagerID,
			testEmployeeCode,
			testJobTitle,
			"FULL_TIME",
			startDate,
			"OFFICE",
			"ACTIVE",
			createdAt,
			updatedAt,
		}
	}

	tests := []struct {
		name    string
		mutate  func([]any)
		wantErr error
	}{
		{name: "invalid id", mutate: func(a []any) { a[0] = "bad" }, wantErr: ErrInvalidEmployeeID},
		{name: "empty tenant", mutate: func(a []any) { a[1] = "" }, wantErr: ErrTenantIDCannotBeEmpty},
		{name: "invalid membership", mutate: func(a []any) { a[2] = "bad" }, wantErr: ErrInvalidMembershipID},
		{name: "invalid branch", mutate: func(a []any) { a[3] = "bad" }, wantErr: ErrInvalidBranchID},
		{name: "invalid department", mutate: func(a []any) { a[4] = "bad" }, wantErr: ErrInvalidDepartmentID},
		{name: "self manager", mutate: func(a []any) { a[5] = testEmployeeID }, wantErr: ErrEmployeeCannotManageSelf},
		{name: "invalid code", mutate: func(a []any) { a[6] = "A_1" }, wantErr: ErrInvalidEmployeeCode},
		{name: "empty title", mutate: func(a []any) { a[7] = "" }, wantErr: ErrInvalidJobTitle},
		{name: "invalid employment type", mutate: func(a []any) { a[8] = "UNKNOWN" }, wantErr: ErrInvalidEmploymentType},
		{name: "zero start date", mutate: func(a []any) { a[9] = time.Time{} }, wantErr: ErrInvalidEmploymentStartDate},
		{name: "invalid work mode", mutate: func(a []any) { a[10] = "UNKNOWN" }, wantErr: ErrInvalidWorkMode},
		{name: "invalid status", mutate: func(a []any) { a[11] = "UNKNOWN" }, wantErr: ErrInvalidEmployeeStatus},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := newArgs()
			tt.mutate(args)

			emp, err := ReconstituteEmployee(
				args[0].(string),
				args[1].(string),
				args[2].(string),
				args[3].(string),
				args[4].(string),
				args[5].(string),
				args[6].(string),
				args[7].(string),
				args[8].(string),
				args[9].(time.Time),
				args[10].(string),
				args[11].(string),
				args[12].(time.Time),
				args[13].(time.Time),
			)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ReconstituteEmployee() error = %v, want %v", err, tt.wantErr)
			}
			if emp != nil {
				t.Fatalf("ReconstituteEmployee() = %v, want nil", emp)
			}
		})
	}
}

func TestEmployeeLifecycle(t *testing.T) {
	employee, err := validEmployeeArgs(t).newEmployee()
	if err != nil {
		t.Fatalf("newEmployee: %v", err)
	}

	if err := employee.Suspend(); !errors.Is(err, ErrInvalidEmployeeStatusTransition) {
		t.Fatalf("Suspend from INVITED error = %v, want %v", err, ErrInvalidEmployeeStatusTransition)
	}
	if err := employee.PlaceOnLeave(); !errors.Is(err, ErrInvalidEmployeeStatusTransition) {
		t.Fatalf("PlaceOnLeave from INVITED error = %v, want %v", err, ErrInvalidEmployeeStatusTransition)
	}

	if err := employee.Activate(); err != nil {
		t.Fatalf("Activate from INVITED error = %v", err)
	}
	if employee.Status() != EmployeeStatusActive || !employee.IsActive() {
		t.Fatalf("status after Activate = %q", employee.Status())
	}
	// Idempotent activate.
	if err := employee.Activate(); err != nil {
		t.Fatalf("idempotent Activate error = %v", err)
	}

	if err := employee.PlaceOnLeave(); err != nil {
		t.Fatalf("PlaceOnLeave error = %v", err)
	}
	if employee.Status() != EmployeeStatusOnLeave {
		t.Fatalf("status after PlaceOnLeave = %q", employee.Status())
	}
	if err := employee.Suspend(); !errors.Is(err, ErrInvalidEmployeeStatusTransition) {
		t.Fatalf("Suspend from ON_LEAVE error = %v, want %v", err, ErrInvalidEmployeeStatusTransition)
	}
	if err := employee.Activate(); err != nil {
		t.Fatalf("Activate from ON_LEAVE error = %v", err)
	}

	if err := employee.Suspend(); err != nil {
		t.Fatalf("Suspend error = %v", err)
	}
	if employee.Status() != EmployeeStatusSuspended {
		t.Fatalf("status after Suspend = %q", employee.Status())
	}
	if err := employee.Activate(); err != nil {
		t.Fatalf("Activate from SUSPENDED error = %v", err)
	}

	employee.Deactivate()
	if employee.Status() != EmployeeStatusDeactivated || employee.IsActive() {
		t.Fatalf("status after Deactivate = %q", employee.Status())
	}
	// Idempotent deactivate.
	prevUpdated := employee.UpdatedAt()
	employee.Deactivate()
	if !employee.UpdatedAt().Equal(prevUpdated) {
		t.Error("idempotent Deactivate should not update UpdatedAt")
	}

	if err := employee.Activate(); !errors.Is(err, ErrInvalidEmployeeStatusTransition) {
		t.Fatalf("Activate after Deactivate error = %v, want %v", err, ErrInvalidEmployeeStatusTransition)
	}
}

func TestEmployeeMutations(t *testing.T) {
	employee, err := validEmployeeArgs(t).newEmployee()
	if err != nil {
		t.Fatalf("newEmployee: %v", err)
	}

	if err := employee.AssignBranch("bad"); !errors.Is(err, ErrInvalidBranchID) {
		t.Fatalf("AssignBranch invalid error = %v", err)
	}
	if err := employee.AssignBranch(""); err != nil || employee.BranchID() != "" {
		t.Fatalf("AssignBranch clear = (%q, %v)", employee.BranchID(), err)
	}

	if err := employee.AssignDepartment("bad"); !errors.Is(err, ErrInvalidDepartmentID) {
		t.Fatalf("AssignDepartment invalid error = %v", err)
	}
	if err := employee.AssignDepartment("ode-new"); err != nil || employee.DepartmentID() != "ode-new" {
		t.Fatalf("AssignDepartment = (%q, %v)", employee.DepartmentID(), err)
	}

	if err := employee.AssignManager(testEmployeeID); !errors.Is(err, ErrEmployeeCannotManageSelf) {
		t.Fatalf("AssignManager self error = %v", err)
	}
	if err := employee.AssignManager("emp-other"); err != nil || employee.ManagerID() != "emp-other" {
		t.Fatalf("AssignManager = (%q, %v)", employee.ManagerID(), err)
	}

	if err := employee.ChangeEmployeeCode(nil); !errors.Is(err, ErrEmptyEmployeeCode) {
		t.Fatalf("ChangeEmployeeCode nil error = %v", err)
	}
	newCode, _ := NewEmployeeCode("EMP-999")
	if err := employee.ChangeEmployeeCode(newCode); err != nil || employee.EmployeeCode().Value() != "EMP-999" {
		t.Fatalf("ChangeEmployeeCode = (%q, %v)", employee.EmployeeCode().Value(), err)
	}

	newTitle, _ := NewJobTitle("Staff Engineer")
	newStart := time.Date(2026, time.January, 2, 9, 0, 0, 0, time.UTC)
	if err := employee.UpdateProfile(
		"obr-new",
		"ode-updated",
		"",
		newTitle,
		EmploymentTypePartTime,
		newStart,
		WorkModeRemote,
	); err != nil {
		t.Fatalf("UpdateProfile unexpected error = %v", err)
	}
	if employee.BranchID() != "obr-new" ||
		employee.DepartmentID() != "ode-updated" ||
		employee.ManagerID() != "" ||
		employee.JobTitle().Value() != "Staff Engineer" ||
		employee.EmploymentType() != EmploymentTypePartTime ||
		!employee.EmploymentStartDate().Equal(newStart) ||
		employee.WorkMode() != WorkModeRemote {
		t.Error("UpdateProfile did not update all fields")
	}

	// Failed UpdateProfile must not partially mutate fields.
	if err := employee.UpdateProfile(
		"bad-branch",
		"ode-ignored",
		"",
		newTitle,
		EmploymentTypeIntern,
		newStart,
		WorkModeOffice,
	); !errors.Is(err, ErrInvalidBranchID) {
		t.Fatalf("UpdateProfile invalid branch error = %v, want %v", err, ErrInvalidBranchID)
	}
	if employee.DepartmentID() != "ode-updated" || employee.EmploymentType() != EmploymentTypePartTime {
		t.Error("failed UpdateProfile must not partially mutate employee")
	}
}
