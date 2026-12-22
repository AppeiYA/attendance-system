package organization

import (
	organizationin "github.com/AppeiYA/attendance-system/internal/organization/ports/in"
	organizationout "github.com/AppeiYA/attendance-system/internal/organization/ports/out"
	branchusecase "github.com/AppeiYA/attendance-system/internal/organization/usecase/branch"
	departmentusecase "github.com/AppeiYA/attendance-system/internal/organization/usecase/department"
)

type Dependencies struct {
	Branches     organizationout.BranchRepository
	Departments  organizationout.DepartmentRepository
	Transactions organizationout.TransactionManager
	IDs          organizationout.IDGenerator
}

// Module exposes the organization domain through its inbound ports.
type Module struct {
	PortIn *organizationin.PortIn
}

// NewModule constructs the organization use cases and exposes their ports.
func NewModule(dependencies Dependencies) (*Module, error) {
	branches, err := branchusecase.New(branchusecase.Dependencies{
		Branches:     dependencies.Branches,
		Transactions: dependencies.Transactions,
		IDs:          dependencies.IDs,
	})
	if err != nil {
		return nil, err
	}
	departments, err := departmentusecase.New(departmentusecase.Dependencies{
		Departments:  dependencies.Departments,
		Transactions: dependencies.Transactions,
		IDs:          dependencies.IDs,
	})
	if err != nil {
		return nil, err
	}
	return &Module{PortIn: &organizationin.PortIn{
		Branches:    branches,
		Departments: departments,
	}}, nil
}
