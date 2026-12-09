package config

import (
	"fmt"
	"net"
	"strings"
)

// PlatformConfig holds the settings that are specific to the platform
// authentication surface. Platform users are a separate identity space from
// tenant users, so their access can be restricted independently.
type PlatformConfig struct {
	// IPAllowlist is empty when no restriction is configured. When it is not
	// empty, only requests from an address or network in the list may use the
	// platform routes.
	IPAllowlist []string
}

// LoadPlatformConfig reads the optional IP allowlist.
//
// The allowlist accepts comma-separated IP addresses and CIDR networks. An
// invalid entry is a startup error rather than a silent no-op: falling back to
// "allow everything" because of a typo would defeat the point of the control.
func LoadPlatformConfig() (*PlatformConfig, error) {
	allowlist := make([]string, 0)
	raw := strings.TrimSpace(getEnv("PLATFORM_IP_ALLOWLIST", ""))
	if raw != "" {
		for _, entry := range strings.Split(raw, ",") {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			if err := validateIPOrCIDR(entry); err != nil {
				return nil, fmt.Errorf("PLATFORM_IP_ALLOWLIST entry %q: %w", entry, err)
			}
			allowlist = append(allowlist, entry)
		}
	}

	return &PlatformConfig{IPAllowlist: allowlist}, nil
}

func validateIPOrCIDR(value string) error {
	if net.ParseIP(value) != nil {
		return nil
	}
	if _, _, err := net.ParseCIDR(value); err != nil {
		return fmt.Errorf("must be an IP address or CIDR network")
	}
	return nil
}
