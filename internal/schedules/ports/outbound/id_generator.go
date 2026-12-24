package schedulesout

// IDGenerator produces prefixed, collision-resistant identifiers for
// scheduling aggregates.
type IDGenerator interface {
	GenerateID(prefix string) (string, error)
}
