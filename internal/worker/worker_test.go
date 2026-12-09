package worker

import (
	"testing"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
)

func TestNewRequiresConfig(t *testing.T) {
	if _, err := New(nil, nil); err == nil {
		t.Fatal("New(nil, nil) succeeded, want error")
	}
}

func TestDefaultRegistrarsRequiresConfig(t *testing.T) {
	if _, err := DefaultRegistrars(nil, nil); err == nil {
		t.Fatal("DefaultRegistrars(nil, nil) succeeded, want error")
	}
}

func TestDefaultRegistrarsReturnsErrorOnInvalidResendConfig(t *testing.T) {
	cfg := &config.Config{
		Email: config.EmailConfig{
			Provider: config.EmailProviderResend,
			Resend:   &config.ResendConfig{},
		},
	}

	if _, err := DefaultRegistrars(cfg, nil); err == nil {
		t.Fatal("DefaultRegistrars succeeded with missing Resend API key, want error")
	}
}

func TestDefaultRegistrarsFallsBackToNoopSender(t *testing.T) {
	cfg := &config.Config{
		Email: config.EmailConfig{
			Provider: config.EmailProviderNoop,
		},
	}

	registrars, err := DefaultRegistrars(cfg, nil)
	if err != nil {
		t.Fatalf("DefaultRegistrars: %v", err)
	}
	if len(registrars) != 1 || registrars[0] == nil {
		t.Fatalf("got registrars %v, want 1 non-nil registrar", registrars)
	}
}
