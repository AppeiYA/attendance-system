package config

type EmailProvider string
const (
	EmailProviderResend EmailProvider = "resend"
	EmailProviderNoop   EmailProvider = "noop"
)
func (e EmailProvider) IsValid() bool {
	switch e {
	case EmailProviderResend, EmailProviderNoop:
		return true
	default:
		return false
	}
}

type EmailConfig struct {
	Resend *ResendConfig
	Provider EmailProvider
}

func LoadEmailConfig() *EmailConfig {
	var provider = EmailProvider(getEnv("EMAIL_PROVIDER", "noop"))
	if !provider.IsValid() {
		provider = EmailProviderNoop
	}

	var resendConfig *ResendConfig
	if provider == EmailProviderResend {
		resendConfig = LoadResendConfig()
	}
	return &EmailConfig{
		Resend: resendConfig,
		Provider: provider,
	}
}