package organizationout

// IDGenerator generates the prefixed string identifiers used by organization
// aggregates (for example shareddomain.OrganizationBranchIDPrefix).
type IDGenerator interface {
	GenerateID(prefix string) (string, error)
}
