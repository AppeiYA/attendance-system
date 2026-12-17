package employee

import (
	employeein "github.com/AppeiYA/attendance-system/internal/employee/ports/inbound"
	employeeusecase "github.com/AppeiYA/attendance-system/internal/employee/usecase"
)

// Module exposes the employee domain through its inbound port.
type Module struct {
	PortIn *employeein.InvitationPortIn
}

// NewModule constructs the employee use cases and exposes their inbound port.
func NewModule(cfg employeeusecase.Config, dependencies employeeusecase.Dependencies) (*Module, error) {
	portIn, err := employeeusecase.New(cfg, dependencies)
	if err != nil {
		return nil, err
	}
	return &Module{PortIn: portIn}, nil
}
