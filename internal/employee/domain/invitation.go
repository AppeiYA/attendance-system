package domain

import (
	"strings"
	"time"

	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"
)

var (
	ErrInvalidInvitationID               = customerrors.NewBadRequestError("invalid invitation ID")
	ErrInvalidInvitedBy                  = customerrors.NewBadRequestError("invited_by is required")
	ErrInvalidInvitedEmail               = customerrors.NewBadRequestError("invalid invited email")
	ErrInvalidInvitationExpiry           = customerrors.NewBadRequestError("invitation expiry must be in the future")
	ErrInvalidInvitationTimestamp        = customerrors.NewBadRequestError("invitation timestamp is required")
	ErrInvalidInvitationStatusTransition = customerrors.NewBadRequestError("invalid invitation status transition")
	ErrInvitationAlreadyAccepted         = customerrors.NewConflictError("invitation has already been accepted")
	ErrInvitationRevoked                 = customerrors.NewBadRequestError("invitation has been revoked")
	ErrInvitationExpired                 = customerrors.NewBadRequestError("invitation has expired")
	ErrInvitationNotExpired              = customerrors.NewBadRequestError("invitation has not expired yet")
	ErrInconsistentInvitationState       = customerrors.NewInternalServerError("inconsistent invitation state")
)

type Invitation struct {
	id           string
	tenantID     string
	membershipID string
	invitedBy    string
	invitedEmail *shareddomain.Email
	tokenHash    *InvitationTokenHash
	status       InvitationStatus
	expiresAt    time.Time
	acceptedAt   *time.Time
	revokedAt    *time.Time
	createdAt    time.Time
}

func NewInvitation(
	id,
	tenantID,
	membershipID,
	invitedBy string,
	invitedEmail *shareddomain.Email,
	tokenHash *InvitationTokenHash,
	expiresAt time.Time,
) (*Invitation, error) {
	if err := validateInvitationIdentity(id, tenantID, membershipID, invitedBy); err != nil {
		return nil, err
	}
	if invitedEmail == nil || invitedEmail.IsZero() {
		return nil, ErrInvalidInvitedEmail
	}
	if tokenHash == nil || tokenHash.IsZero() {
		return nil, ErrInvalidInvitationTokenHash
	}

	now := time.Now().UTC()
	if expiresAt.IsZero() || !expiresAt.After(now) {
		return nil, ErrInvalidInvitationExpiry
	}

	return &Invitation{
		id:           id,
		tenantID:     tenantID,
		membershipID: membershipID,
		invitedBy:    invitedBy,
		invitedEmail: invitedEmail,
		tokenHash:    tokenHash,
		status:       InvitationStatusPending,
		expiresAt:    expiresAt.UTC(),
		createdAt:    now,
	}, nil
}

// ReconstituteInvitation rebuilds an invitation from persisted columns. It
// validates every stored value so a corrupted row cannot enter the domain unnoticed.
func ReconstituteInvitation(
	id,
	tenantID,
	membershipID,
	invitedBy,
	invitedEmail,
	tokenHash,
	status string,
	expiresAt time.Time,
	acceptedAt,
	revokedAt *time.Time,
	createdAt time.Time,
) (*Invitation, error) {
	if err := validateInvitationIdentity(id, tenantID, membershipID, invitedBy); err != nil {
		return nil, err
	}

	parsedEmail, err := shareddomain.NewEmail(invitedEmail)
	if err != nil {
		return nil, ErrInvalidInvitedEmail
	}
	parsedTokenHash, err := NewInvitationTokenHash(tokenHash)
	if err != nil {
		return nil, err
	}
	parsedStatus, err := ParseInvitationStatus(status)
	if err != nil {
		return nil, err
	}
	if expiresAt.IsZero() {
		return nil, ErrInvalidInvitationExpiry
	}
	if err := validatePersistedTimestamps(parsedStatus, acceptedAt, revokedAt); err != nil {
		return nil, err
	}

	return &Invitation{
		id:           id,
		tenantID:     tenantID,
		membershipID: membershipID,
		invitedBy:    invitedBy,
		invitedEmail: parsedEmail,
		tokenHash:    parsedTokenHash,
		status:       parsedStatus,
		expiresAt:    expiresAt.UTC(),
		acceptedAt:   cloneUTCTimePtr(acceptedAt),
		revokedAt:    cloneUTCTimePtr(revokedAt),
		createdAt:    createdAt.UTC(),
	}, nil
}

func validateInvitationIdentity(id, tenantID, membershipID, invitedBy string) error {
	if !hasIDPrefix(id, shareddomain.EmployeeInvitationIDPrefix) {
		return ErrInvalidInvitationID
	}
	if strings.TrimSpace(tenantID) == "" {
		return ErrTenantIDCannotBeEmpty
	}
	if !hasIDPrefix(membershipID, shareddomain.MembershipIDPrefix) {
		return ErrInvalidMembershipID
	}
	if strings.TrimSpace(invitedBy) == "" {
		return ErrInvalidInvitedBy
	}
	return nil
}

func validatePersistedTimestamps(status InvitationStatus, acceptedAt, revokedAt *time.Time) error {
	switch status {
	case InvitationStatusAccepted:
		if acceptedAt == nil || revokedAt != nil {
			return ErrInconsistentInvitationState
		}
	case InvitationStatusRevoked:
		if revokedAt == nil || acceptedAt != nil {
			return ErrInconsistentInvitationState
		}
	default:
		if acceptedAt != nil || revokedAt != nil {
			return ErrInconsistentInvitationState
		}
	}
	return nil
}

func cloneUTCTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	utc := t.UTC()
	return &utc
}

func (i *Invitation) ID() string {
	return i.id
}

func (i *Invitation) TenantID() string {
	return i.tenantID
}

func (i *Invitation) MembershipID() string {
	return i.membershipID
}

func (i *Invitation) InvitedBy() string {
	return i.invitedBy
}

func (i *Invitation) InvitedEmail() *shareddomain.Email {
	return i.invitedEmail
}

func (i *Invitation) TokenHash() *InvitationTokenHash {
	return i.tokenHash
}

func (i *Invitation) Status() InvitationStatus {
	return i.status
}

func (i *Invitation) ExpiresAt() time.Time {
	return i.expiresAt
}

func (i *Invitation) AcceptedAt() *time.Time {
	return cloneUTCTimePtr(i.acceptedAt)
}

func (i *Invitation) RevokedAt() *time.Time {
	return cloneUTCTimePtr(i.revokedAt)
}

func (i *Invitation) CreatedAt() time.Time {
	return i.createdAt
}

func (i *Invitation) IsExpired(now time.Time) bool {
	return !i.expiresAt.After(now.UTC())
}

func (i *Invitation) MatchesTokenHash(candidate *InvitationTokenHash) bool {
	return i.tokenHash != nil && i.tokenHash.Equals(candidate)
}

func (i *Invitation) CanAccept(now time.Time) bool {
	return i.status.CanTransitionTo(InvitationStatusAccepted) && !i.IsExpired(now)
}

// MarkDelivered records that the invitation notification was delivered. It is idempotent.
func (i *Invitation) MarkDelivered() error {
	if i.status == InvitationStatusDelivered {
		return nil
	}
	if !i.status.CanTransitionTo(InvitationStatusDelivered) {
		return ErrInvalidInvitationStatusTransition
	}
	i.status = InvitationStatusDelivered
	return nil
}

// MarkFailed records that delivering the invitation failed. It is idempotent.
func (i *Invitation) MarkFailed() error {
	if i.status == InvitationStatusFailed {
		return nil
	}
	if !i.status.CanTransitionTo(InvitationStatusFailed) {
		return ErrInvalidInvitationStatusTransition
	}
	i.status = InvitationStatusFailed
	return nil
}

// ReissueToken replaces the invitation's stored token hash and expiry time so
// a new link can be delivered. Only non-terminal invitations can be reissued.
// The caller is responsible for updating delivery status after enqueueing.
func (i *Invitation) ReissueToken(tokenHash *InvitationTokenHash, expiresAt, at time.Time) error {
	if tokenHash == nil || tokenHash.IsZero() {
		return ErrInvalidInvitationTokenHash
	}
	if at.IsZero() {
		return ErrInvalidInvitationTimestamp
	}
	if expiresAt.IsZero() || !expiresAt.After(at.UTC()) {
		return ErrInvalidInvitationExpiry
	}
	switch i.status {
	case InvitationStatusAccepted:
		return ErrInvitationAlreadyAccepted
	case InvitationStatusRevoked:
		return ErrInvitationRevoked
	case InvitationStatusExpired:
		return ErrInvitationExpired
	}
	if i.status.IsTerminal() {
		return ErrInvalidInvitationStatusTransition
	}

	i.tokenHash = tokenHash
	i.expiresAt = expiresAt.UTC()
	return nil
}

// Accept marks a delivered, non-expired invitation as accepted at the supplied time.
func (i *Invitation) Accept(at time.Time) error {
	if at.IsZero() {
		return ErrInvalidInvitationTimestamp
	}
	switch i.status {
	case InvitationStatusAccepted:
		return ErrInvitationAlreadyAccepted
	case InvitationStatusRevoked:
		return ErrInvitationRevoked
	case InvitationStatusExpired:
		return ErrInvitationExpired
	}
	if !i.status.CanTransitionTo(InvitationStatusAccepted) {
		return ErrInvalidInvitationStatusTransition
	}
	if i.IsExpired(at) {
		return ErrInvitationExpired
	}

	acceptedAt := at.UTC()
	i.status = InvitationStatusAccepted
	i.acceptedAt = &acceptedAt
	return nil
}

// Revoke cancels a non-terminal invitation at the supplied time.
func (i *Invitation) Revoke(at time.Time) error {
	if at.IsZero() {
		return ErrInvalidInvitationTimestamp
	}
	if !i.status.CanTransitionTo(InvitationStatusRevoked) {
		return ErrInvalidInvitationStatusTransition
	}

	revokedAt := at.UTC()
	i.status = InvitationStatusRevoked
	i.revokedAt = &revokedAt
	return nil
}

// Expire transitions a non-terminal invitation to EXPIRED once its expiry time has passed.
func (i *Invitation) Expire(at time.Time) error {
	if at.IsZero() {
		return ErrInvalidInvitationTimestamp
	}
	if !i.status.CanTransitionTo(InvitationStatusExpired) {
		return ErrInvalidInvitationStatusTransition
	}
	if !i.IsExpired(at) {
		return ErrInvitationNotExpired
	}

	i.status = InvitationStatusExpired
	return nil
}
