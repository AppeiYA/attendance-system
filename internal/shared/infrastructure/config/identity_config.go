package config

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
	"time"
)

// IdentityConfig holds the settings for the generic identity module.
//
// Access tokens are RS256 JWTs. The private key signs, every entry in
// PublicKeysPEM verifies, and ActiveKeyID selects the key used for new tokens.
// Keeping old public keys configured is what makes key rotation possible
// without invalidating tokens that are still within their lifetime.
type IdentityConfig struct {
	Issuer           string
	UserAudience     string
	PlatformAudience string

	PrivateKeyPEM []byte
	ActiveKeyID   string
	PublicKeysPEM map[string][]byte

	UserAccessTTL      time.Duration
	UserRefreshTTL     time.Duration
	PlatformAccessTTL  time.Duration
	PlatformRefreshTTL time.Duration
	Leeway             time.Duration

	// MaxActiveSessions caps a user's live refresh sessions. A new login
	// evicts the least-recently-used session once the cap is reached.
	MaxActiveSessions int

	VerificationTokenTTL       time.Duration
	VerificationResendCooldown time.Duration

	PasswordResetTokenTTL        time.Duration
	PasswordResetRequestCooldown time.Duration
	PasswordResetMaxPerHour      int

	CleanupRetention        time.Duration
	UnverifiedUserRetention time.Duration

	// BcryptCost is passed to the password hasher. Zero means the hasher's
	// default cost.
	BcryptCost int
}

const (
	defaultActiveKeyID = "primary"

	defaultUserAccessTTL      = 15 * time.Minute
	defaultUserRefreshTTL     = 7 * 24 * time.Hour
	defaultPlatformAccessTTL  = 10 * time.Minute
	defaultPlatformRefreshTTL = 8 * time.Hour
	defaultIdentityLeeway     = 30 * time.Second
	defaultMaxActiveSessions  = 5

	defaultVerificationTokenTTL       = 24 * time.Hour
	defaultVerificationResendCooldown = time.Minute

	defaultPasswordResetTokenTTL        = time.Hour
	defaultPasswordResetRequestCooldown = time.Minute
	defaultPasswordResetMaxPerHour      = 5

	defaultCleanupRetention        = 7 * 24 * time.Hour
	defaultUnverifiedUserRetention = 7 * 24 * time.Hour
)

// LoadIdentityConfig loads token, verification, reset and cleanup settings.
//
// RSA keys are read from JWT_PRIVATE_KEY_PATH and JWT_PUBLIC_KEYS. When the
// private key path is absent outside production an ephemeral key pair is
// generated so development and tests start without provisioning secrets. In
// production the private key is required.
func LoadIdentityConfig() (*IdentityConfig, error) {
	appEnv := Environment(getEnv("APP_ENV", string(DevEnv)))
	production := appEnv == ProdEnv

	issuer := getEnv("JWT_ISSUER", "attendance-system")
	userAudience := getEnv("JWT_USER_AUDIENCE", "attendance-system:user")
	platformAudience := getEnv("JWT_PLATFORM_AUDIENCE", "attendance-system:platform")

	userAccessTTL, err := getTimeDurationEnv("JWT_USER_ACCESS_TTL", defaultUserAccessTTL)
	if err != nil {
		return nil, err
	}
	userRefreshTTL, err := getTimeDurationEnv("JWT_USER_REFRESH_TTL", defaultUserRefreshTTL)
	if err != nil {
		return nil, err
	}
	platformAccessTTL, err := getTimeDurationEnv("JWT_PLATFORM_ACCESS_TTL", defaultPlatformAccessTTL)
	if err != nil {
		return nil, err
	}
	platformRefreshTTL, err := getTimeDurationEnv("JWT_PLATFORM_REFRESH_TTL", defaultPlatformRefreshTTL)
	if err != nil {
		return nil, err
	}
	leeway, err := getTimeDurationEnv("JWT_LEEWAY", defaultIdentityLeeway)
	if err != nil {
		return nil, err
	}

	maxActiveSessions, err := getIntEnv("MAX_ACTIVE_SESSIONS", defaultMaxActiveSessions)
	if err != nil {
		return nil, err
	}

	if userRefreshTTL <= userAccessTTL {
		return nil, ErrJWTRefreshTTLNotLongerThanAccess
	}
	if platformRefreshTTL <= platformAccessTTL {
		return nil, fmt.Errorf("platform refresh token TTL must be greater than the access token TTL")
	}

	verificationTTL, err := getTimeDurationEnv("EMAIL_VERIFICATION_TOKEN_TTL", defaultVerificationTokenTTL)
	if err != nil {
		return nil, err
	}
	verificationCooldown, err := getTimeDurationEnv("EMAIL_VERIFICATION_RESEND_COOLDOWN", defaultVerificationResendCooldown)
	if err != nil {
		return nil, err
	}

	resetTTL, err := getTimeDurationEnv("PASSWORD_RESET_TOKEN_TTL", defaultPasswordResetTokenTTL)
	if err != nil {
		return nil, err
	}
	resetCooldown, err := getTimeDurationEnv("PASSWORD_RESET_REQUEST_COOLDOWN", defaultPasswordResetRequestCooldown)
	if err != nil {
		return nil, err
	}
	resetMax, err := getIntEnv("PASSWORD_RESET_MAX_PER_HOUR", defaultPasswordResetMaxPerHour)
	if err != nil {
		return nil, err
	}

	cleanupRetention, err := getTimeDurationEnv("IDENTITY_CLEANUP_RETENTION", defaultCleanupRetention)
	if err != nil {
		return nil, err
	}
	unverifiedRetention, err := getTimeDurationEnv("UNVERIFIED_USER_RETENTION", defaultUnverifiedUserRetention)
	if err != nil {
		return nil, err
	}

	bcryptCost, err := getIntEnv("PASSWORD_BCRYPT_COST", 0)
	if err != nil {
		return nil, err
	}

	privatePEM, publicKeys, activeKeyID, err := loadOrGenerateKeys(production)
	if err != nil {
		return nil, err
	}

	if userAccessTTL <= 0 || userRefreshTTL <= 0 ||
		platformAccessTTL <= 0 || platformRefreshTTL <= 0 {
		return nil, fmt.Errorf("identity token lifetimes must be positive")
	}
	if maxActiveSessions <= 0 {
		return nil, fmt.Errorf("MAX_ACTIVE_SESSIONS must be positive")
	}
	if verificationTTL <= 0 || resetTTL <= 0 {
		return nil, fmt.Errorf("identity token TTLs must be positive")
	}
	if resetMax <= 0 {
		return nil, fmt.Errorf("PASSWORD_RESET_MAX_PER_HOUR must be positive")
	}
	if cleanupRetention <= 0 || unverifiedRetention <= 0 {
		return nil, fmt.Errorf("identity cleanup retention must be positive")
	}

	return &IdentityConfig{
		Issuer:           issuer,
		UserAudience:     userAudience,
		PlatformAudience: platformAudience,
		PrivateKeyPEM:    privatePEM,
		ActiveKeyID:      activeKeyID,
		PublicKeysPEM:    publicKeys,

		UserAccessTTL:      userAccessTTL,
		UserRefreshTTL:     userRefreshTTL,
		PlatformAccessTTL:  platformAccessTTL,
		PlatformRefreshTTL: platformRefreshTTL,
		Leeway:             leeway,
		MaxActiveSessions:  maxActiveSessions,

		VerificationTokenTTL:       verificationTTL,
		VerificationResendCooldown: verificationCooldown,

		PasswordResetTokenTTL:        resetTTL,
		PasswordResetRequestCooldown: resetCooldown,
		PasswordResetMaxPerHour:      resetMax,

		CleanupRetention:        cleanupRetention,
		UnverifiedUserRetention: unverifiedRetention,

		BcryptCost: bcryptCost,
	}, nil
}

func loadOrGenerateKeys(production bool) ([]byte, map[string][]byte, string, error) {
	activeKeyID := getEnv("JWT_PRIVATE_KEY_KID", defaultActiveKeyID)

	privatePath := strings.TrimSpace(getEnv("JWT_PRIVATE_KEY_PATH", ""))
	publicSpec := strings.TrimSpace(getEnv("JWT_PUBLIC_KEYS", ""))

	if privatePath == "" {
		if production {
			return nil, nil, "", fmt.Errorf(
				"JWT_PRIVATE_KEY_PATH is required in production",
			)
		}
		privatePEM, publicPEM, err := generateRSAKeyPair()
		if err != nil {
			return nil, nil, "", err
		}
		return privatePEM, map[string][]byte{activeKeyID: publicPEM}, activeKeyID, nil
	}

	privatePEM, err := os.ReadFile(privatePath)
	if err != nil {
		return nil, nil, "", fmt.Errorf("read JWT private key: %w", err)
	}
	if _, err := parseRSAPrivateKey(privatePEM); err != nil {
		return nil, nil, "", fmt.Errorf("parse JWT private key: %w", err)
	}

	publicKeys := make(map[string][]byte)
	if publicSpec != "" {
		for _, entry := range strings.Split(publicSpec, ",") {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			kid, path, ok := strings.Cut(entry, "=")
			if !ok || strings.TrimSpace(kid) == "" || strings.TrimSpace(path) == "" {
				return nil, nil, "", fmt.Errorf(
					"JWT_PUBLIC_KEYS entry %q must be kid=path", entry,
				)
			}
			kid = strings.TrimSpace(kid)
			path = strings.TrimSpace(path)
			if _, exists := publicKeys[kid]; exists {
				return nil, nil, "", fmt.Errorf("duplicate JWT public key id %q", kid)
			}
			publicPEM, err := os.ReadFile(path)
			if err != nil {
				return nil, nil, "", fmt.Errorf("read JWT public key %q: %w", kid, err)
			}
			if _, err := parseRSAPublicKey(publicPEM); err != nil {
				return nil, nil, "", fmt.Errorf("parse JWT public key %q: %w", kid, err)
			}
			publicKeys[kid] = publicPEM
		}
	}

	if len(publicKeys) == 0 {
		privateKey, err := parseRSAPrivateKey(privatePEM)
		if err != nil {
			return nil, nil, "", fmt.Errorf("parse JWT private key: %w", err)
		}
		publicPEM, err := encodeRSAPublicKey(&privateKey.PublicKey)
		if err != nil {
			return nil, nil, "", err
		}
		publicKeys[activeKeyID] = publicPEM
	}
	if _, ok := publicKeys[activeKeyID]; !ok {
		return nil, nil, "", fmt.Errorf(
			"active JWT key id %q has no configured public key", activeKeyID,
		)
	}

	return privatePEM, publicKeys, activeKeyID, nil
}

func generateRSAKeyPair() ([]byte, []byte, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, fmt.Errorf("generate RSA key: %w", err)
	}
	privatePEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})
	publicPEM, err := encodeRSAPublicKey(&key.PublicKey)
	if err != nil {
		return nil, nil, err
	}
	return privatePEM, publicPEM, nil
}

func encodeRSAPublicKey(key *rsa.PublicKey) ([]byte, error) {
	der, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return nil, fmt.Errorf("marshal RSA public key: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), nil
}

func parseRSAPrivateKey(raw []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err == nil {
		return key, nil
	}
	anyKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaKey, ok := anyKey.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("private key is not RSA")
	}
	return rsaKey, nil
}

func parseRSAPublicKey(raw []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}
	if key, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return key, nil
	}
	anyKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaKey, ok := anyKey.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("public key is not RSA")
	}
	return rsaKey, nil
}
