package domain

import customerrors "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/errors"

var (
	ErrInvalidInvitationStatus = customerrors.NewBadRequestError("invalid invitation status")
)

type InvitationStatus string

const (
	InvitationStatusPending   InvitationStatus = "PENDING"
	InvitationStatusDelivered InvitationStatus = "DELIVERED"
	InvitationStatusFailed    InvitationStatus = "FAILED"
	InvitationStatusAccepted  InvitationStatus = "ACCEPTED"
	InvitationStatusRevoked   InvitationStatus = "REVOKED"
	InvitationStatusExpired   InvitationStatus = "EXPIRED"
)

var validInvitationTransitions = map[InvitationStatus][]InvitationStatus{
	InvitationStatusPending:   {InvitationStatusDelivered, InvitationStatusAccepted, InvitationStatusRevoked, InvitationStatusExpired, InvitationStatusFailed},
	InvitationStatusDelivered: {InvitationStatusPending, InvitationStatusAccepted, InvitationStatusRevoked, InvitationStatusExpired},
	InvitationStatusFailed:    {InvitationStatusPending, InvitationStatusDelivered, InvitationStatusRevoked, InvitationStatusExpired},
	InvitationStatusAccepted:  {},
	InvitationStatusRevoked:   {},
	InvitationStatusExpired:   {InvitationStatusPending},
}

func (iss InvitationStatus) CanTransitionTo(target InvitationStatus) bool {
	validTransitions, exists := validInvitationTransitions[iss]
	if !exists {
		return false
	}

	for _, status := range validTransitions {
		if status == target {
			return true
		}
	}
	return false
}

func (iss InvitationStatus) IsValid() bool {
	switch iss {
	case InvitationStatusPending,
		InvitationStatusDelivered,
		InvitationStatusFailed,
		InvitationStatusAccepted,
		InvitationStatusRevoked,
		InvitationStatusExpired:
		return true
	default:
		return false
	}
}

func (iss InvitationStatus) String() string {
	return string(iss)
}

func (iss InvitationStatus) IsTerminal() bool {
	switch iss {
	case InvitationStatusAccepted, InvitationStatusRevoked, InvitationStatusExpired:
		return true
	default:
		return false
	}
}

func ParseInvitationStatus(value string) (InvitationStatus, error) {
	status := InvitationStatus(value)
	if !status.IsValid() {
		return "", ErrInvalidInvitationStatus
	}
	return status, nil
}
