package employeeout

// PasswordHasher hashes invitee passwords before they are handed to the
// identity boundary. Plaintext passwords never leave the use case.
type PasswordHasher interface {
	HashPassword(password string) (string, error)
}
