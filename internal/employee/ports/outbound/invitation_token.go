package employeeout

// InvitationTokenGenerator produces a cryptographically secure plaintext
// invitation token. The raw token is sent to the invitee; only its hash is
// persisted.
type InvitationTokenGenerator interface {
	// Generate returns a new random token or an error if the underlying entropy
	// source fails.
	Generate() (string, error)
}

// InvitationTokenHasher derives a deterministic hash from a plaintext token
// and verifies candidates against stored hashes.
type InvitationTokenHasher interface {
	// Hash returns a 64-character lowercase hexadecimal hash of token.
	Hash(token string) string

	// Verify reports whether candidate produces the same hash as storedHash.
	Verify(storedHash, candidate string) bool
}
