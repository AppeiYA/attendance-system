package config

import (
	"fmt"
	"strings"
	"time"
)

type RateLimitConfig struct {
	RegisterLimit            int
	RegisterWindow           time.Duration
	VerifyEmailLimit         int
	VerifyEmailWindow        time.Duration
	ResendVerificationLimit  int
	ResendVerificationWindow time.Duration
	LoginLimit               int
	LoginWindow              time.Duration
	RefreshLimit             int
	RefreshWindow            time.Duration
	LogoutLimit              int
	LogoutWindow             time.Duration
	ForgotPasswordLimit      int
	ForgotPasswordWindow     time.Duration
	ResetPasswordLimit       int
	ResetPasswordWindow      time.Duration

	// Platform authentication deliberately uses tighter buckets than the
	// tenant user surface: there are far fewer legitimate platform operators,
	// so a lower ceiling costs nothing and raises the cost of guessing.
	PlatformLoginLimit    int
	PlatformLoginWindow   time.Duration
	PlatformRefreshLimit  int
	PlatformRefreshWindow time.Duration
	PlatformLogoutLimit   int
	PlatformLogoutWindow  time.Duration

	TrustedProxies []string
}

func LoadRateLimitConfig() (*RateLimitConfig, error) {
	registerLimit, err := getIntEnv("RATE_LIMIT_REGISTER_MAX", 10)
	if err != nil {
		return nil, err
	}
	registerWindow, err := getTimeDurationEnv("RATE_LIMIT_REGISTER_WINDOW", time.Hour)
	if err != nil {
		return nil, err
	}
	verifyEmailLimit, err := getIntEnv("RATE_LIMIT_VERIFY_EMAIL_MAX", 20)
	if err != nil {
		return nil, err
	}
	verifyEmailWindow, err := getTimeDurationEnv("RATE_LIMIT_VERIFY_EMAIL_WINDOW", time.Minute)
	if err != nil {
		return nil, err
	}
	resendVerificationLimit, err := getIntEnv("RATE_LIMIT_RESEND_VERIFICATION_MAX", 3)
	if err != nil {
		return nil, err
	}
	resendVerificationWindow, err := getTimeDurationEnv(
		"RATE_LIMIT_RESEND_VERIFICATION_WINDOW", 15*time.Minute,
	)
	if err != nil {
		return nil, err
	}
	loginLimit, err := getIntEnv("RATE_LIMIT_LOGIN_MAX", 5)
	if err != nil {
		return nil, err
	}
	loginWindow, err := getTimeDurationEnv("RATE_LIMIT_LOGIN_WINDOW", 15*time.Minute)
	if err != nil {
		return nil, err
	}
	refreshLimit, err := getIntEnv("RATE_LIMIT_REFRESH_MAX", 10)
	if err != nil {
		return nil, err
	}
	refreshWindow, err := getTimeDurationEnv("RATE_LIMIT_REFRESH_WINDOW", time.Minute)
	if err != nil {
		return nil, err
	}
	logoutLimit, err := getIntEnv("RATE_LIMIT_LOGOUT_MAX", 20)
	if err != nil {
		return nil, err
	}
	logoutWindow, err := getTimeDurationEnv("RATE_LIMIT_LOGOUT_WINDOW", time.Minute)
	if err != nil {
		return nil, err
	}
	forgotPasswordLimit, err := getIntEnv("RATE_LIMIT_FORGOT_PASSWORD_MAX", 5)
	if err != nil {
		return nil, err
	}
	forgotPasswordWindow, err := getTimeDurationEnv("RATE_LIMIT_FORGOT_PASSWORD_WINDOW", 15*time.Minute)
	if err != nil {
		return nil, err
	}
	resetPasswordLimit, err := getIntEnv("RATE_LIMIT_RESET_PASSWORD_MAX", 10)
	if err != nil {
		return nil, err
	}
	resetPasswordWindow, err := getTimeDurationEnv("RATE_LIMIT_RESET_PASSWORD_WINDOW", 15*time.Minute)
	if err != nil {
		return nil, err
	}
	platformLoginLimit, err := getIntEnv("RATE_LIMIT_PLATFORM_LOGIN_MAX", 3)
	if err != nil {
		return nil, err
	}
	platformLoginWindow, err := getTimeDurationEnv(
		"RATE_LIMIT_PLATFORM_LOGIN_WINDOW", 15*time.Minute,
	)
	if err != nil {
		return nil, err
	}
	platformRefreshLimit, err := getIntEnv("RATE_LIMIT_PLATFORM_REFRESH_MAX", 5)
	if err != nil {
		return nil, err
	}
	platformRefreshWindow, err := getTimeDurationEnv(
		"RATE_LIMIT_PLATFORM_REFRESH_WINDOW", time.Minute,
	)
	if err != nil {
		return nil, err
	}
	platformLogoutLimit, err := getIntEnv("RATE_LIMIT_PLATFORM_LOGOUT_MAX", 10)
	if err != nil {
		return nil, err
	}
	platformLogoutWindow, err := getTimeDurationEnv(
		"RATE_LIMIT_PLATFORM_LOGOUT_WINDOW", time.Minute,
	)
	if err != nil {
		return nil, err
	}

	// TRUSTED_PROXIES is the canonical setting. The older
	// RATE_LIMIT_TRUSTED_PROXIES name is kept as a fallback for existing
	// deployments. An empty list means Gin trusts no proxy at all.
	values := getEnv("TRUSTED_PROXIES", "")
	if values == "" {
		values = getEnv("RATE_LIMIT_TRUSTED_PROXIES", "")
	}
	proxies := make([]string, 0)
	for _, value := range strings.Split(values, ",") {
		value = strings.TrimSpace(value)
		if value != "" {
			proxies = append(proxies, value)
		}
	}

	if loginLimit <= 0 || refreshLimit <= 0 || logoutLimit <= 0 ||
		forgotPasswordLimit <= 0 || resetPasswordLimit <= 0 ||
		registerLimit <= 0 || verifyEmailLimit <= 0 || resendVerificationLimit <= 0 ||
		platformLoginLimit <= 0 || platformRefreshLimit <= 0 || platformLogoutLimit <= 0 {
		return nil, fmt.Errorf("rate limit maximums must be positive")
	}
	if loginWindow <= 0 || refreshWindow <= 0 || logoutWindow <= 0 ||
		forgotPasswordWindow <= 0 || resetPasswordWindow <= 0 ||
		registerWindow <= 0 || verifyEmailWindow <= 0 || resendVerificationWindow <= 0 ||
		platformLoginWindow <= 0 || platformRefreshWindow <= 0 || platformLogoutWindow <= 0 {
		return nil, fmt.Errorf("rate limit windows must be positive")
	}
	if platformLoginLimit > loginLimit || platformRefreshLimit > refreshLimit {
		return nil, fmt.Errorf(
			"platform rate limits must not be looser than the user rate limits",
		)
	}

	return &RateLimitConfig{
		RegisterLimit:            registerLimit,
		RegisterWindow:           registerWindow,
		VerifyEmailLimit:         verifyEmailLimit,
		VerifyEmailWindow:        verifyEmailWindow,
		ResendVerificationLimit:  resendVerificationLimit,
		ResendVerificationWindow: resendVerificationWindow,
		LoginLimit:               loginLimit,
		LoginWindow:              loginWindow,
		RefreshLimit:             refreshLimit,
		RefreshWindow:            refreshWindow,
		LogoutLimit:              logoutLimit,
		LogoutWindow:             logoutWindow,
		ForgotPasswordLimit:      forgotPasswordLimit,
		ForgotPasswordWindow:     forgotPasswordWindow,
		ResetPasswordLimit:       resetPasswordLimit,
		ResetPasswordWindow:      resetPasswordWindow,

		PlatformLoginLimit:    platformLoginLimit,
		PlatformLoginWindow:   platformLoginWindow,
		PlatformRefreshLimit:  platformRefreshLimit,
		PlatformRefreshWindow: platformRefreshWindow,
		PlatformLogoutLimit:   platformLogoutLimit,
		PlatformLogoutWindow:  platformLogoutWindow,

		TrustedProxies: proxies,
	}, nil
}
