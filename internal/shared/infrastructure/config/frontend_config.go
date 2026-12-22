package config

import (
	"fmt"
	"net/url"
)

type FrontendConfig struct {
	VerificationPath  string
	BaseURL           string
	PasswordResetPath string
	InvitationPath    string
}

func LoadFrontendConfig() (*FrontendConfig, error) {
	baseURL := getEnv("FRONTEND_BASE_URL", "http://localhost:3000")
	parsedBaseURL, err := url.Parse(baseURL)
	if err != nil || (parsedBaseURL.Scheme != "http" && parsedBaseURL.Scheme != "https") ||
		parsedBaseURL.Host == "" || parsedBaseURL.User != nil ||
		parsedBaseURL.RawQuery != "" || parsedBaseURL.Fragment != "" {
		return nil, fmt.Errorf("FRONTEND_BASE_URL must be an absolute HTTP or HTTPS URL")
	}

	verificationPath := getEnv("FRONTEND_VERIFICATION_PATH", "/verify-email")
	if err := validateFrontendPath(verificationPath); err != nil {
		return nil, fmt.Errorf("invalid FRONTEND_VERIFICATION_PATH: %w", err)
	}

	passwordResetPath := getEnv("FRONTEND_PASSWORD_RESET_PATH", "/reset-password")
	if err := validateFrontendPath(passwordResetPath); err != nil {
		return nil, fmt.Errorf("invalid FRONTEND_PASSWORD_RESET_PATH: %w", err)
	}

	invitationPath := getEnv("FRONTEND_INVITATION_PATH", "/accept-invitation")
	if err := validateFrontendPath(invitationPath); err != nil {
		return nil, fmt.Errorf("invalid FRONTEND_INVITATION_PATH: %w", err)
	}

	return &FrontendConfig{
		VerificationPath:  verificationPath,
		BaseURL:           baseURL,
		PasswordResetPath: passwordResetPath,
		InvitationPath:    invitationPath,
	}, nil
}

func validateFrontendPath(path string) error {
	parsedPath, err := url.Parse(path)
	if err != nil || parsedPath.IsAbs() || parsedPath.Host != "" ||
		parsedPath.RawQuery != "" || parsedPath.Fragment != "" ||
		parsedPath.Path == "" || parsedPath.Path[0] != '/' || len(parsedPath.Path) > 1 && parsedPath.Path[1] == '/' {
		return fmt.Errorf("must be an absolute path without query or fragment")
	}
	return nil
}
