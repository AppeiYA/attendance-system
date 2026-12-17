package employeeout

import "time"

// InvitationTask is the serialized payload consumed by the employee
// invitation worker. It contains the action URL rather than the raw token so
// the worker only has to perform delivery.
type InvitationTask struct {
	To        string    `json:"to"`
	ActionURL string    `json:"action_url"`
	ExpiresAt time.Time `json:"expires_at"`
}
