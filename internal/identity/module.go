package identity

import (
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
	identityusecase "github.com/AppeiYA/attendance-system/internal/identity/usecase"
)

// Module exposes the identity domain through its inbound port.
type Module struct {
	PortIn *identityin.PortIn
}

// NewModule constructs the identity use cases and exposes their inbound port.
func NewModule(cfg identityusecase.Config, dependencies identityusecase.Dependencies) (*Module, error) {
	portIn, err := identityusecase.New(cfg, dependencies)
	if err != nil {
		return nil, err
	}
	return &Module{PortIn: portIn}, nil
}
