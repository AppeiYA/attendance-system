package employeeout

// IDGenerator produces prefixed, collision-resistant identifiers for employee
// aggregates and related records.
type IDGenerator interface {
	GenerateID(prefix string) (string, error)
}
