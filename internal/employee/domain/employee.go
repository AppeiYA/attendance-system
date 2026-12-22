package domain

import (
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidEmployeeID               = customerrors.NewBadRequestError("invalid employee ID")
	ErrTenantIDCannotBeEmpty           = customerrors.NewBadRequestError("tenant ID cannot be empty")
	ErrEmployeeCodeAlreadyExists       = customerrors.NewConflictError("employee code already exists")
	ErrEmployeeEmailAlreadyExists      = customerrors.NewConflictError("an employee or invitation with this email already exists")
	ErrInvalidMembershipID             = customerrors.NewBadRequestError("invalid membership ID")
	ErrInvalidBranchID                 = customerrors.NewBadRequestError("invalid branch ID")
	ErrInvalidDepartmentID             = customerrors.NewBadRequestError("invalid department ID")
	ErrInvalidManagerID                = customerrors.NewBadRequestError("invalid manager ID")
	ErrEmployeeCannotManageSelf        = customerrors.NewBadRequestError("employee cannot be their own manager")
	ErrInvalidEmploymentStartDate      = customerrors.NewBadRequestError("employment start date is required")
	ErrEmploymentStartDateNotFuture    = customerrors.NewBadRequestError("employment start date must be in the future")
	ErrInvalidEmployeeStatusTransition = customerrors.NewBadRequestError("invalid employee status transition")
)

type Employee struct {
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
	createdAt           time.Time
	updatedAt           time.Time
}

func NewEmployee(
	id,
	tenantID,
	membershipID,
	branchID,
	departmentID,
	managerID string,
	employeeCode *EmployeeCode,
	jobTitle *JobTitle,
	employmentType EmploymentType,
	employmentStartDate time.Time,
	workMode WorkMode,
	status EmployeeStatus,
) (*Employee, error) {
	if err := validateEmployeeIdentity(id, tenantID, membershipID); err != nil {
		return nil, err
	}
	if err := validateOptionalAssignments(id, branchID, departmentID, managerID); err != nil {
		return nil, err
	}
	if employeeCode == nil || employeeCode.IsZero() {
		return nil, ErrEmptyEmployeeCode
	}
	if err := validateEmploymentTerms(jobTitle, employmentType, employmentStartDate, workMode); err != nil {
		return nil, err
	}
	if !employmentStartDate.After(time.Now()) {
		return nil, ErrEmploymentStartDateNotFuture
	}
	if !status.IsValid() {
		return nil, ErrInvalidEmployeeStatus
	}

	now := time.Now().UTC()
	return &Employee{
		id:                  id,
		tenantID:            tenantID,
		membershipID:        membershipID,
		branchID:            branchID,
		departmentID:        departmentID,
		managerID:           managerID,
		employeeCode:        employeeCode,
		jobTitle:            jobTitle,
		employmentType:      employmentType,
		employmentStartDate: employmentStartDate.UTC(),
		workMode:            workMode,
		status:              status,
		createdAt:           now,
		updatedAt:           now,
	}, nil
}

// ReconstituteEmployee rebuilds an employee from persisted columns. It validates
// every stored value so a corrupted row cannot enter the domain unnoticed.
func ReconstituteEmployee(
	id,
	tenantID,
	membershipID,
	branchID,
	departmentID,
	managerID,
	employeeCode,
	jobTitle,
	employmentType string,
	employmentStartDate time.Time,
	workMode,
	status string,
	createdAt,
	updatedAt time.Time,
) (*Employee, error) {
	if err := validateEmployeeIdentity(id, tenantID, membershipID); err != nil {
		return nil, err
	}
	if err := validateOptionalAssignments(id, branchID, departmentID, managerID); err != nil {
		return nil, err
	}

	parsedCode, err := NewEmployeeCode(employeeCode)
	if err != nil {
		return nil, err
	}
	parsedTitle, err := NewJobTitle(jobTitle)
	if err != nil {
		return nil, err
	}
	parsedEmploymentType, err := ParseEmploymentType(employmentType)
	if err != nil {
		return nil, err
	}
	if employmentStartDate.IsZero() {
		return nil, ErrInvalidEmploymentStartDate
	}
	parsedWorkMode, err := ParseWorkMode(workMode)
	if err != nil {
		return nil, err
	}
	parsedStatus, err := ParseEmployeeStatus(status)
	if err != nil {
		return nil, err
	}

	return &Employee{
		id:                  id,
		tenantID:            tenantID,
		membershipID:        membershipID,
		branchID:            branchID,
		departmentID:        departmentID,
		managerID:           managerID,
		employeeCode:        parsedCode,
		jobTitle:            parsedTitle,
		employmentType:      parsedEmploymentType,
		employmentStartDate: employmentStartDate.UTC(),
		workMode:            parsedWorkMode,
		status:              parsedStatus,
		createdAt:           createdAt.UTC(),
		updatedAt:           updatedAt.UTC(),
	}, nil
}

func validateEmployeeIdentity(id, tenantID, membershipID string) error {
	if !hasIDPrefix(id, shareddomain.EmployeeIDPrefix) {
		return ErrInvalidEmployeeID
	}
	if strings.TrimSpace(tenantID) == "" {
		return ErrTenantIDCannotBeEmpty
	}
	if !hasIDPrefix(membershipID, shareddomain.MembershipIDPrefix) {
		return ErrInvalidMembershipID
	}
	return nil
}

func validateEmploymentTerms(
	jobTitle *JobTitle,
	employmentType EmploymentType,
	employmentStartDate time.Time,
	workMode WorkMode,
) error {
	if jobTitle == nil || jobTitle.IsZero() {
		return ErrInvalidJobTitle
	}
	if !employmentType.IsValid() {
		return ErrInvalidEmploymentType
	}
	if employmentStartDate.IsZero() {
		return ErrInvalidEmploymentStartDate
	}
	if !workMode.IsValid() {
		return ErrInvalidWorkMode
	}
	return nil
}

func validateOptionalAssignments(employeeID, branchID, departmentID, managerID string) error {
	if err := validateOptionalBranchID(branchID); err != nil {
		return err
	}
	if err := validateOptionalDepartmentID(departmentID); err != nil {
		return err
	}
	return validateOptionalManagerID(employeeID, managerID)
}

func validateOptionalBranchID(branchID string) error {
	if branchID != "" && !hasIDPrefix(branchID, shareddomain.OrganizationBranchIDPrefix) {
		return ErrInvalidBranchID
	}
	return nil
}

func validateOptionalDepartmentID(departmentID string) error {
	if departmentID != "" && !hasIDPrefix(departmentID, shareddomain.OrganizationDepartmentIDPrefix) {
		return ErrInvalidDepartmentID
	}
	return nil
}

func validateOptionalManagerID(employeeID, managerID string) error {
	if managerID == "" {
		return nil
	}
	if !hasIDPrefix(managerID, shareddomain.EmployeeIDPrefix) {
		return ErrInvalidManagerID
	}
	if managerID == employeeID {
		return ErrEmployeeCannotManageSelf
	}
	return nil
}

func hasIDPrefix(id, prefix string) bool {
	return id != "" && strings.HasPrefix(id, prefix+"-")
}

func (e *Employee) ID() string {
	return e.id
}

func (e *Employee) TenantID() string {
	return e.tenantID
}

func (e *Employee) MembershipID() string {
	return e.membershipID
}

func (e *Employee) BranchID() string {
	return e.branchID
}

func (e *Employee) DepartmentID() string {
	return e.departmentID
}

func (e *Employee) ManagerID() string {
	return e.managerID
}

func (e *Employee) EmployeeCode() *EmployeeCode {
	return e.employeeCode
}

func (e *Employee) JobTitle() *JobTitle {
	return e.jobTitle
}

func (e *Employee) EmploymentType() EmploymentType {
	return e.employmentType
}

func (e *Employee) EmploymentStartDate() time.Time {
	return e.employmentStartDate
}

func (e *Employee) WorkMode() WorkMode {
	return e.workMode
}

func (e *Employee) Status() EmployeeStatus {
	return e.status
}

func (e *Employee) IsActive() bool {
	return e.status == EmployeeStatusActive
}

func (e *Employee) CreatedAt() time.Time {
	return e.createdAt
}

func (e *Employee) UpdatedAt() time.Time {
	return e.updatedAt
}

func (e *Employee) AssignBranch(branchID string) error {
	if err := validateOptionalBranchID(branchID); err != nil {
		return err
	}
	e.branchID = branchID
	e.touch()
	return nil
}

func (e *Employee) AssignDepartment(departmentID string) error {
	if err := validateOptionalDepartmentID(departmentID); err != nil {
		return err
	}
	e.departmentID = departmentID
	e.touch()
	return nil
}

func (e *Employee) AssignManager(managerID string) error {
	if err := validateOptionalManagerID(e.id, managerID); err != nil {
		return err
	}
	e.managerID = managerID
	e.touch()
	return nil
}

func (e *Employee) ChangeEmployeeCode(employeeCode *EmployeeCode) error {
	if employeeCode == nil || employeeCode.IsZero() {
		return ErrEmptyEmployeeCode
	}
	e.employeeCode = employeeCode
	e.touch()
	return nil
}

func (e *Employee) UpdateProfile(
	branchID,
	departmentID,
	managerID string,
	jobTitle *JobTitle,
	employmentType EmploymentType,
	employmentStartDate time.Time,
	workMode WorkMode,
) error {
	if err := validateOptionalAssignments(e.id, branchID, departmentID, managerID); err != nil {
		return err
	}
	if err := validateEmploymentTerms(jobTitle, employmentType, employmentStartDate, workMode); err != nil {
		return err
	}

	e.branchID = branchID
	e.departmentID = departmentID
	e.managerID = managerID
	e.jobTitle = jobTitle
	e.employmentType = employmentType
	e.employmentStartDate = employmentStartDate.UTC()
	e.workMode = workMode
	e.touch()
	return nil
}

// Activate transitions an invited, on-leave, or suspended employee to active.
func (e *Employee) Activate() error {
	return e.transitionTo(EmployeeStatusActive)
}

// PlaceOnLeave transitions an active employee to on-leave.
func (e *Employee) PlaceOnLeave() error {
	return e.transitionTo(EmployeeStatusOnLeave)
}

// Suspend locks an active employee account.
func (e *Employee) Suspend() error {
	return e.transitionTo(EmployeeStatusSuspended)
}

// Deactivate offboards an employee from any status. It is idempotent.
func (e *Employee) Deactivate() {
	if e.status == EmployeeStatusDeactivated {
		return
	}
	e.status = EmployeeStatusDeactivated
	e.touch()
}

func (e *Employee) transitionTo(target EmployeeStatus) error {
	if e.status == target {
		return nil
	}
	if !e.status.CanTransitionTo(target) {
		return ErrInvalidEmployeeStatusTransition
	}
	e.status = target
	e.touch()
	return nil
}

func (e *Employee) touch() {
	e.updatedAt = time.Now().UTC()
}
