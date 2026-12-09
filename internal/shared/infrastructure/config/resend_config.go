package config

import "time"

type ResendConfig struct {
	APIKey     string
	From       string
	FromName   string
	BaseURL    string        // optional, defaults to the Resend API (handy for tests)
	Timeout    time.Duration // optional, defaults to 10s
}

func LoadResendConfig() *ResendConfig {
	timeout, err := getTimeDurationEnv("RESEND_TIMEOUT", 10*time.Second)
	if err != nil {
		timeout = 10 * time.Second
	}
	return &ResendConfig{
		APIKey:    getEnv("RESEND_API_KEY", ""),
		From:      getEnv("EMAIL_FROM", ""),
		FromName:  getEnv("EMAIL_FROM_NAME", "Attendance System"),
		BaseURL:   getEnv("RESEND_BASE_URL", ""),
		Timeout:   timeout,
	}
}