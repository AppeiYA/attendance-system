package platform

import (
	platformin "github.com/AppeiYA/attendance-system/internal/platform/ports/in"
	platformusecase "github.com/AppeiYA/attendance-system/internal/platform/usecase"
)

// Module exposes the platform domain through its inbound port.
type Module struct {
	PortIn *platformin.PortIn
}

// NewModule constructs the platform use cases and exposes their inbound port.
func NewModule(dependencies platformusecase.Dependencies) (*Module, error) {
	portIn, err := platformusecase.New(dependencies)
	if err != nil {
		return nil, err
	}
	return &Module{PortIn: portIn}, nil
}
