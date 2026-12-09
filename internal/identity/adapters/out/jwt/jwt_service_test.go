package jwtadapter

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	identityout "github.com/AppeiYA/attendance-system/internal/identity/ports/out"
)

func TestUserTokenRoundTripsAuthVersion(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	service := &Service{
		privateKey:    privateKey,
		publicKeys:    map[string]*rsa.PublicKey{"test": &privateKey.PublicKey},
		activeKeyID:   "test",
		issuer:        "attendance-test",
		userAudience:  "attendance-test:user",
		userAccessTTL: time.Minute,
		leeway:        time.Second,
		now:           func() time.Time { return time.Now().UTC() },
	}
	token, err := service.GenerateUserToken(context.Background(), identityout.AccessTokenClaims{
		Subject:     "usr-test",
		SessionID:   "ses-test",
		AuthVersion: 7,
	})
	if err != nil {
		t.Fatalf("GenerateUserToken: %v", err)
	}

	claims, err := service.ValidateUserToken(context.Background(), token.Value)
	if err != nil {
		t.Fatalf("ValidateUserToken: %v", err)
	}
	if claims.AuthVersion != 7 {
		t.Fatalf("AuthVersion = %d, want 7", claims.AuthVersion)
	}
}
