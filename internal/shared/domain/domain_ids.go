package shareddomain

// Prefixes used by generator.IDGenerator for the string identifiers this
// codebase stores. Keeping them in one place makes it impossible for two
// aggregates to share an identifier space by accident.
const (
	UserIDPrefix = "usr"
	// TenantIDPrefix             = "ten"
	MembershipIDPrefix             = "mem"
	RefreshSessionIDPrefix         = "ses"
	VerificationTokenIDPrefix      = "evt"
	PasswordResetTokenIDPrefix     = "prt"
	PlatformUserIDPrefix           = "pfu"
	PlatformAuditIDPrefix          = "pal"
	OrganizationBranchIDPrefix     = "obr"
	OrganizationDepartmentIDPrefix = "ode"
	EmployeeIDPrefix               = "emp"
	EmployeeInvitationIDPrefix     = "eiv"
	ScheduleIDPrefix                    = "sch"
	ScheduleDayIDPrefix                 = "sdy"
	ShiftDefinitionIDPrefix             = "shd"
	EmployeeScheduleAssignmentIDPrefix  = "esa"
	ShiftInstanceIDPrefix               = "shi"
)
