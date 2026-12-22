package usecase_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	employeedomain "github.com/AppeiYA/attendance-system/internal/employee/domain"
	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeout "github.com/AppeiYA/attendance-system/internal/employee/ports/outbound"
	employeeusecase "github.com/AppeiYA/attendance-system/internal/employee/usecase"
	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
)

const (
	ifTestTenantID     = "8f14e45f-ea3c-4b8a-a1b2-3c4d5e6f7a8b"
	ifTestAdminMemID   = "mem-admin"
	ifTestAdminUserID  = "usr-admin"
	ifTestEmployeeCode = "EMP-002"
)

type inviteFixture struct {
	portIn      *employeein.InvitationPortIn
	invitations *fakeInvitationRepository
	employees   *fakeEmployeeRepository
	sender      *fakeSender
}

func newInviteFixture(t *testing.T) *inviteFixture {
	t.Helper()

	invitations := &fakeInvitationRepository{}
	employees := &fakeEmployeeRepository{}
	sender := &fakeSender{}
	ids := &fakeIDGenerator{}

	portIn, err := employeeusecase.New(
		employeeusecase.Config{InvitationTTL: time.Hour},
		employeeusecase.Dependencies{
			Employees:    employees,
			Invitations:  invitations,
			Memberships:  &fakeMembershipReader{},
			Identity:     &fakeIdentityReader{t: t},
			Tokens:       &fakeTokenGenerator{},
			TokenHasher:  fakeTokenHasher{},
			Sender:       sender,
			IDs:          ids,
			Transactions: &fakeTransactionManager{},
			Accounts:     &fakeAccountProvisioner{},
		},
	)
	if err != nil {
		t.Fatalf("employeeusecase.New() unexpected error = %v", err)
	}

	return &inviteFixture{
		portIn:      portIn,
		invitations: invitations,
		employees:   employees,
		sender:      sender,
	}
}

func TestEmployeeUsecaseRequiresInvitationAccountProvisioner(t *testing.T) {
	_, err := employeeusecase.New(employeeusecase.Config{}, employeeusecase.Dependencies{
		Employees:    &fakeEmployeeRepository{},
		Invitations:  &fakeInvitationRepository{},
		Memberships:  &fakeMembershipReader{},
		Identity:     &fakeIdentityReader{t: t},
		Tokens:       &fakeTokenGenerator{},
		TokenHasher:  fakeTokenHasher{},
		Sender:       &fakeSender{},
		IDs:          &fakeIDGenerator{},
		Transactions: &fakeTransactionManager{},
	})
	if err == nil {
		t.Fatal("employeeusecase.New() succeeded without an invitation account provisioner")
	}
}

func TestEmployeeUsecaseRejectsInvalidInvitationTokenHasherOutput(t *testing.T) {
	_, err := employeeusecase.New(employeeusecase.Config{}, employeeusecase.Dependencies{
		Employees:    &fakeEmployeeRepository{},
		Invitations:  &fakeInvitationRepository{},
		Memberships:  &fakeMembershipReader{},
		Identity:     &fakeIdentityReader{t: t},
		Tokens:       &fakeTokenGenerator{},
		TokenHasher:  malformedTokenHasher{},
		Sender:       &fakeSender{},
		IDs:          &fakeIDGenerator{},
		Transactions: &fakeTransactionManager{},
		Accounts:     &fakeAccountProvisioner{},
	})
	if err == nil {
		t.Fatal("employeeusecase.New() succeeded with an invalid invitation token hash format")
	}
}

func validInviteRequest() employeein.InviteEmployeeRequest {
	return employeein.InviteEmployeeRequest{
		TenantID:              ifTestTenantID,
		InvitedByMembershipID: ifTestAdminMemID,
		InvitedEmail:          "New.Hire@Example.com",
		EmployeeCode:          ifTestEmployeeCode,
		JobTitle:              "Software Engineer",
		EmploymentType:        "FULL_TIME",
		WorkMode:              "OFFICE",
		EmploymentStartDate:   time.Now().UTC().Add(24 * time.Hour),
	}
}

func TestInviteEmployeeRejectsDuplicateEmail(t *testing.T) {
	fixture := newInviteFixture(t)
	fixture.employees.findByEmailFn = func(_ context.Context, tenantID, email string) (*employeedomain.Employee, error) {
		if tenantID != ifTestTenantID {
			t.Errorf("FindByEmail tenantID = %q, want %q", tenantID, ifTestTenantID)
		}
		if email != "new.hire@example.com" {
			t.Errorf("FindByEmail email = %q, want lowercased address", email)
		}
		return &employeedomain.Employee{}, nil
	}

	req := validInviteRequest()
	req.EmployeeCode = "EMP-999"

	_, err := fixture.portIn.InviteEmployee.Execute(context.Background(), req)
	if !errors.Is(err, employeedomain.ErrEmployeeEmailAlreadyExists) {
		t.Fatalf("Execute() error = %v, want %v", err, employeedomain.ErrEmployeeEmailAlreadyExists)
	}
	if len(fixture.employees.saved) != 0 || len(fixture.invitations.items) != 0 {
		t.Fatalf("duplicate email must not create records: employees=%d invitations=%d",
			len(fixture.employees.saved), len(fixture.invitations.items))
	}
	if fixture.sender.calls != 0 {
		t.Fatalf("sender calls = %d, want 0", fixture.sender.calls)
	}
}

func TestInviteEmployeePropagatesEmailLookupError(t *testing.T) {
	fixture := newInviteFixture(t)
	lookupErr := errors.New("email lookup failed")
	fixture.employees.findByEmailFn = func(context.Context, string, string) (*employeedomain.Employee, error) {
		return nil, lookupErr
	}

	_, err := fixture.portIn.InviteEmployee.Execute(context.Background(), validInviteRequest())
	if !errors.Is(err, lookupErr) {
		t.Fatalf("Execute() error = %v, want %v", err, lookupErr)
	}
	if len(fixture.employees.saved) != 0 || len(fixture.invitations.items) != 0 {
		t.Fatal("lookup failure must not create records")
	}
}

func TestInviteEmployeeCreatesInvitationWhenEmailIsNew(t *testing.T) {
	fixture := newInviteFixture(t)
	fixture.employees.findByEmailFn = func(_ context.Context, tenantID, email string) (*employeedomain.Employee, error) {
		for _, invitation := range fixture.invitations.items {
			if invitation.TenantID() == tenantID && invitation.InvitedEmail().Value() == email {
				return &employeedomain.Employee{}, nil
			}
		}
		return nil, employeeout.ErrEmployeeNotFound
	}

	response, err := fixture.portIn.InviteEmployee.Execute(context.Background(), validInviteRequest())
	if err != nil {
		t.Fatalf("Execute() unexpected error = %v", err)
	}
	if response.InvitedEmail != "new.hire@example.com" {
		t.Errorf("InvitedEmail = %q, want %q", response.InvitedEmail, "new.hire@example.com")
	}
	if len(fixture.employees.saved) != 1 || len(fixture.invitations.items) != 1 {
		t.Fatalf("expected new records: employees=%d invitations=%d",
			len(fixture.employees.saved), len(fixture.invitations.items))
	}
	if fixture.sender.calls != 1 {
		t.Fatalf("sender calls = %d, want 1", fixture.sender.calls)
	}

	req := validInviteRequest()
	req.EmployeeCode = "EMP-003"
	if _, err := fixture.portIn.InviteEmployee.Execute(context.Background(), req); !errors.Is(err, employeedomain.ErrEmployeeEmailAlreadyExists) {
		t.Fatalf("second invite error = %v, want %v", err, employeedomain.ErrEmployeeEmailAlreadyExists)
	}
	if fixture.sender.calls != 1 || len(fixture.employees.saved) != 1 || len(fixture.invitations.items) != 1 {
		t.Fatalf("duplicate invite created side effects: sender=%d employees=%d invitations=%d",
			fixture.sender.calls, len(fixture.employees.saved), len(fixture.invitations.items))
	}
}

func TestInviteEmployeeRejectsDuplicateEmailAfterInvitationAccepted(t *testing.T) {
	fixture := newInviteFixture(t)
	fixture.employees.findByEmailFn = func(_ context.Context, tenantID, email string) (*employeedomain.Employee, error) {
		for _, invitation := range fixture.invitations.items {
			if invitation.TenantID() != tenantID ||
				invitation.InvitedEmail().Value() != email ||
				invitation.Status() != employeedomain.InvitationStatusAccepted {
				continue
			}
			for _, employee := range fixture.employees.saved {
				if employee.MembershipID() == invitation.MembershipID() {
					return employee, nil
				}
			}
		}
		return nil, employeeout.ErrEmployeeNotFound
	}

	if _, err := fixture.portIn.InviteEmployee.Execute(context.Background(), validInviteRequest()); err != nil {
		t.Fatalf("first invite error = %v", err)
	}

	invitation := fixture.invitations.items[0]
	if err := invitation.Accept(time.Now().UTC()); err != nil {
		t.Fatalf("Accept() error = %v", err)
	}
	if err := fixture.employees.saved[0].Activate(); err != nil {
		t.Fatalf("Activate() error = %v", err)
	}
	if err := fixture.invitations.Update(context.Background(), invitation); err != nil {
		t.Fatalf("persist accepted invitation: %v", err)
	}

	req := validInviteRequest()
	req.EmployeeCode = "EMP-003"
	if _, err := fixture.portIn.InviteEmployee.Execute(context.Background(), req); !errors.Is(err, employeedomain.ErrEmployeeEmailAlreadyExists) {
		t.Fatalf("second invite error = %v, want %v", err, employeedomain.ErrEmployeeEmailAlreadyExists)
	}
	if len(fixture.employees.saved) != 1 || len(fixture.invitations.items) != 1 || fixture.sender.calls != 1 {
		t.Fatalf("accepted duplicate invite created side effects: employees=%d invitations=%d sender=%d",
			len(fixture.employees.saved), len(fixture.invitations.items), fixture.sender.calls)
	}
}

func TestInviteEmployeeLeavesInvitationPendingAfterEnqueue(t *testing.T) {
	fixture := newInviteFixture(t)

	response, err := fixture.portIn.InviteEmployee.Execute(context.Background(), validInviteRequest())
	if err != nil {
		t.Fatalf("Execute() error = %v, want successful queue result", err)
	}
	if response == nil || fixture.sender.calls != 1 {
		t.Fatalf("expected queued invitation response, response=%v sender calls=%d", response, fixture.sender.calls)
	}
	if len(fixture.invitations.items) != 1 ||
		fixture.invitations.persistedStatus != employeedomain.InvitationStatusPending ||
		fixture.invitations.items[0].Status() != employeedomain.InvitationStatusPending {
		t.Fatal("queued invitation should remain pending until the worker sends the email")
	}
	if fixture.invitations.updateCalls != 0 {
		t.Fatalf("invitation update calls = %d, want 0 before worker delivery", fixture.invitations.updateCalls)
	}
}

func TestResendInvitationLeavesReissuedInvitationPendingAfterEnqueue(t *testing.T) {
	fixture := newInviteFixture(t)
	if _, err := fixture.portIn.InviteEmployee.Execute(context.Background(), validInviteRequest()); err != nil {
		t.Fatalf("InviteEmployee: %v", err)
	}
	invitation := fixture.invitations.items[0]
	if err := invitation.MarkDelivered(); err != nil {
		t.Fatalf("MarkDelivered: %v", err)
	}
	if err := fixture.invitations.Update(context.Background(), invitation); err != nil {
		t.Fatalf("persist delivered invitation: %v", err)
	}

	response, err := fixture.portIn.ResendInvitation.Execute(context.Background(), employeein.ResendInvitationRequest{
		TenantID:              ifTestTenantID,
		InvitedByMembershipID: ifTestAdminMemID,
		InvitationID:          invitation.ID(),
	})
	if err != nil {
		t.Fatalf("ResendInvitation: %v", err)
	}
	if response == nil || fixture.sender.calls != 2 {
		t.Fatalf("expected resend to queue a new email, response=%v sender calls=%d", response, fixture.sender.calls)
	}
	if fixture.invitations.persistedStatus != employeedomain.InvitationStatusPending ||
		invitation.Status() != employeedomain.InvitationStatusPending {
		t.Fatalf("reissued invitation status = %q, want PENDING", invitation.Status())
	}
}

func TestResendInvitationRequiresAuthorizedInviter(t *testing.T) {
	fixture := newInviteFixture(t)
	if _, err := fixture.portIn.InviteEmployee.Execute(context.Background(), validInviteRequest()); err != nil {
		t.Fatalf("InviteEmployee: %v", err)
	}
	invitation := fixture.invitations.items[0]

	_, err := fixture.portIn.ResendInvitation.Execute(context.Background(), employeein.ResendInvitationRequest{
		TenantID:     ifTestTenantID,
		InvitationID: invitation.ID(),
	})
	if !errors.Is(err, employeeout.ErrInviterNotAuthorized) {
		t.Fatalf("ResendInvitation error = %v, want %v", err, employeeout.ErrInviterNotAuthorized)
	}
	if fixture.invitations.updateCalls != 0 || fixture.sender.calls != 1 {
		t.Fatalf("unauthorized resend caused side effects: updates=%d sender calls=%d", fixture.invitations.updateCalls, fixture.sender.calls)
	}
}

func TestRevokeInvitationRequiresAuthorizedInviter(t *testing.T) {
	fixture := newInviteFixture(t)
	if _, err := fixture.portIn.InviteEmployee.Execute(context.Background(), validInviteRequest()); err != nil {
		t.Fatalf("InviteEmployee: %v", err)
	}
	invitation := fixture.invitations.items[0]

	err := fixture.portIn.RevokeInvitation.Execute(context.Background(), employeein.RevokeInvitationRequest{
		TenantID:     ifTestTenantID,
		InvitationID: invitation.ID(),
	})
	if !errors.Is(err, employeeout.ErrInviterNotAuthorized) {
		t.Fatalf("RevokeInvitation error = %v, want %v", err, employeeout.ErrInviterNotAuthorized)
	}
	if fixture.invitations.updateCalls != 0 || invitation.Status() != employeedomain.InvitationStatusPending {
		t.Fatalf("unauthorized revoke caused side effects: updates=%d status=%q", fixture.invitations.updateCalls, invitation.Status())
	}
}

func TestInvitationDeliveryStatusUpdatesOnlyCurrentTokenAttempt(t *testing.T) {
	fixture := newInviteFixture(t)
	if _, err := fixture.portIn.InviteEmployee.Execute(context.Background(), validInviteRequest()); err != nil {
		t.Fatalf("InviteEmployee: %v", err)
	}
	invitation := fixture.invitations.items[0]
	oldTokenHash := invitation.TokenHash().Value()

	status, err := employeeusecase.NewInvitationDeliveryStatusUseCase(
		fixture.invitations,
		&fakeTransactionManager{},
	)
	if err != nil {
		t.Fatalf("NewInvitationDeliveryStatusUseCase: %v", err)
	}
	current, err := status.IsCurrentAttempt(context.Background(), ifTestTenantID, invitation.ID(), oldTokenHash)
	if err != nil || !current {
		t.Fatalf("IsCurrentAttempt = %v, %v; want true, nil", current, err)
	}
	if err := status.MarkDelivered(context.Background(), ifTestTenantID, invitation.ID(), oldTokenHash); err != nil {
		t.Fatalf("MarkDelivered: %v", err)
	}
	if fixture.invitations.persistedStatus != employeedomain.InvitationStatusDelivered {
		t.Fatalf("persisted status = %q, want DELIVERED", fixture.invitations.persistedStatus)
	}

	newTokenHash, err := employeedomain.NewInvitationTokenHash(fmt.Sprintf("%064x", 1))
	if err != nil {
		t.Fatalf("NewInvitationTokenHash: %v", err)
	}
	now := time.Now().UTC()
	if err := invitation.ReissueToken(newTokenHash, now.Add(time.Hour), now); err != nil {
		t.Fatalf("ReissueToken: %v", err)
	}
	if err := fixture.invitations.Update(context.Background(), invitation); err != nil {
		t.Fatalf("persist reissued invitation: %v", err)
	}

	if err := status.MarkDelivered(context.Background(), ifTestTenantID, invitation.ID(), oldTokenHash); err != nil {
		t.Fatalf("MarkDelivered for stale token: %v", err)
	}
	if fixture.invitations.persistedStatus != employeedomain.InvitationStatusPending {
		t.Fatalf("stale worker changed reissued invitation status to %q, want PENDING",
			fixture.invitations.persistedStatus)
	}
	current, err = status.IsCurrentAttempt(context.Background(), ifTestTenantID, invitation.ID(), oldTokenHash)
	if err != nil || current {
		t.Fatalf("IsCurrentAttempt for old token = %v, %v; want false, nil", current, err)
	}
}

type fakeEmployeeRepository struct {
	saved         []*employeedomain.Employee
	findByEmailFn func(context.Context, string, string) (*employeedomain.Employee, error)
}

func (r *fakeEmployeeRepository) Save(_ context.Context, employee *employeedomain.Employee) error {
	r.saved = append(r.saved, employee)
	return nil
}

func (r *fakeEmployeeRepository) FindByID(context.Context, string, string) (*employeedomain.Employee, error) {
	return nil, employeeout.ErrEmployeeNotFound
}

func (r *fakeEmployeeRepository) FindByMembershipID(context.Context, string, string) (*employeedomain.Employee, error) {
	return nil, employeeout.ErrEmployeeNotFound
}

func (r *fakeEmployeeRepository) FindByEmployeeCode(context.Context, string, string) (*employeedomain.Employee, error) {
	return nil, employeeout.ErrEmployeeNotFound
}

func (r *fakeEmployeeRepository) FindByEmail(ctx context.Context, tenantID, email string) (*employeedomain.Employee, error) {
	if r.findByEmailFn != nil {
		return r.findByEmailFn(ctx, tenantID, email)
	}
	return nil, employeeout.ErrEmployeeNotFound
}

func (r *fakeEmployeeRepository) Update(context.Context, *employeedomain.Employee) error {
	return nil
}

func (r *fakeEmployeeRepository) ListByTenantID(context.Context, string, employeeout.EmployeeFilter, int, int) ([]*employeedomain.Employee, error) {
	return nil, nil
}

func (r *fakeEmployeeRepository) CountByTenantID(context.Context, string, employeeout.EmployeeFilter) (int, error) {
	return 0, nil
}

type fakeInvitationRepository struct {
	items           []*employeedomain.Invitation
	updateErr       error
	updateCalls     int
	deliveryUpdates int
	persistedStatus employeedomain.InvitationStatus
}

func (r *fakeInvitationRepository) Save(_ context.Context, invitation *employeedomain.Invitation) error {
	r.items = append(r.items, invitation)
	r.persistedStatus = invitation.Status()
	return nil
}

func (r *fakeInvitationRepository) ExpirePendingByEmail(context.Context, string, string, time.Time) error {
	return nil
}

func (r *fakeInvitationRepository) FindByID(_ context.Context, tenantID, invitationID string) (*employeedomain.Invitation, error) {
	for _, item := range r.items {
		if item.TenantID() == tenantID && item.ID() == invitationID {
			return item, nil
		}
	}
	return nil, employeeout.ErrInvitationNotFound
}

func (r *fakeInvitationRepository) FindByTokenHash(context.Context, string) (*employeedomain.Invitation, error) {
	return nil, employeeout.ErrInvitationNotFound
}

func (r *fakeInvitationRepository) Update(_ context.Context, invitation *employeedomain.Invitation) error {
	r.updateCalls++
	if r.updateErr != nil {
		return r.updateErr
	}
	for i, item := range r.items {
		if item.ID() == invitation.ID() {
			r.items[i] = invitation
			r.persistedStatus = invitation.Status()
			return nil
		}
	}
	return employeeout.ErrInvitationNotFound
}

func (r *fakeInvitationRepository) UpdateDeliveryStatus(
	_ context.Context,
	tenantID, invitationID, tokenHash string,
	status employeedomain.InvitationStatus,
	_ time.Time,
) error {
	for _, item := range r.items {
		if item.TenantID() != tenantID || item.ID() != invitationID ||
			item.TokenHash().Value() != tokenHash {
			continue
		}
		r.deliveryUpdates++
		r.persistedStatus = status
		return nil
	}
	return nil
}

func (r *fakeInvitationRepository) ListByTenantID(context.Context, string, employeeout.InvitationFilter, int, int) ([]*employeedomain.Invitation, error) {
	return nil, nil
}

func (r *fakeInvitationRepository) CountByTenantID(context.Context, string, employeeout.InvitationFilter) (int, error) {
	return 0, nil
}

type fakeMembershipReader struct{}

func (r *fakeMembershipReader) FindMembershipByID(_ context.Context, membershipID string) (*identitydomain.Membership, error) {
	if membershipID != ifTestAdminMemID {
		return nil, errors.New("membership not found")
	}
	tenantID := uuid.MustParse(ifTestTenantID)
	return identitydomain.NewMembership(ifTestAdminMemID, ifTestAdminUserID, tenantID, identitydomain.RoleOwner)
}

type fakeIdentityReader struct {
	t *testing.T
}

func (r *fakeIdentityReader) FindUserByID(_ context.Context, userID string) (*identitydomain.User, error) {
	if userID != ifTestAdminUserID {
		return nil, errors.New("user not found")
	}
	email, err := shareddomain.NewEmail("admin@example.com")
	if err != nil {
		r.t.Fatalf("NewEmail() = %v", err)
	}
	firstName, err := identitydomain.NewUsername("Ada", identitydomain.FirstName)
	if err != nil {
		r.t.Fatalf("NewUsername() = %v", err)
	}
	lastName, err := identitydomain.NewUsername("Admin", identitydomain.LastName)
	if err != nil {
		r.t.Fatalf("NewUsername() = %v", err)
	}
	hash, err := identitydomain.NewPasswordHash("hashed-password")
	if err != nil {
		r.t.Fatalf("NewPasswordHash() = %v", err)
	}
	user, err := identitydomain.NewUser(ifTestAdminUserID, email, firstName, lastName, nil, hash)
	if err != nil {
		r.t.Fatalf("NewUser() = %v", err)
	}
	return user, nil
}

type fakeTokenGenerator struct{}

func (g *fakeTokenGenerator) Generate() (string, error) {
	return "raw-invitation-token", nil
}

type fakeTokenHasher struct{}

type malformedTokenHasher struct{}

func (malformedTokenHasher) Hash(string) string {
	return "prefixed-hmac-value"
}

func (malformedTokenHasher) Verify(string, string) bool {
	return false
}

func (fakeTokenHasher) Hash(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (hasher fakeTokenHasher) Verify(storedHash, candidate string) bool {
	return storedHash == hasher.Hash(candidate)
}

type fakeSender struct {
	calls int
}

func (s *fakeSender) SendInvitation(context.Context, string, string, string, string, string, time.Time) error {
	s.calls++
	return nil
}

type fakeAccountProvisioner struct{}

func (*fakeAccountProvisioner) ProvisionInvitationAccount(context.Context, employeeout.ProvisionInvitationAccountInput) error {
	return nil
}

type fakeIDGenerator struct {
	next int
}

func (g *fakeIDGenerator) GenerateID(prefix string) (string, error) {
	g.next++
	return fmt.Sprintf("%s-%d", prefix, g.next), nil
}

type fakeTransactionManager struct{}

func (fakeTransactionManager) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
