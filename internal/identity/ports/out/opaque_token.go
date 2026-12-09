package identityout

// OpaqueTokenGenerator produces 256-bit opaque tokens and the deterministic
// hash under which they are stored.
type OpaqueTokenGenerator interface {
	Generate() (string, error)
	Hash(token string) string
}