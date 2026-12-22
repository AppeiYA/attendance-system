package config

import "testing"

func isolateIdentityEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", string(DevEnv))
	t.Setenv("JWT_PRIVATE_KEY_PATH", "")
	t.Setenv("JWT_PUBLIC_KEYS", "")
}

func TestLoadIdentityConfig_MaxActiveSessionsDefault(t *testing.T) {
	isolateIdentityEnv(t)
	unsetEnv(t, "MAX_ACTIVE_SESSIONS")

	cfg, err := LoadIdentityConfig()
	if err != nil {
		t.Fatalf("LoadIdentityConfig() error = %v", err)
	}
	if cfg.MaxActiveSessions != defaultMaxActiveSessions {
		t.Fatalf("MaxActiveSessions = %d, want %d", cfg.MaxActiveSessions, defaultMaxActiveSessions)
	}
}

func TestLoadIdentityConfig_MaxActiveSessionsReadsValue(t *testing.T) {
	isolateIdentityEnv(t)
	t.Setenv("MAX_ACTIVE_SESSIONS", "3")

	cfg, err := LoadIdentityConfig()
	if err != nil {
		t.Fatalf("LoadIdentityConfig() error = %v", err)
	}
	if cfg.MaxActiveSessions != 3 {
		t.Fatalf("MaxActiveSessions = %d, want 3", cfg.MaxActiveSessions)
	}
}

func TestLoadIdentityConfig_MaxActiveSessionsRejectsInvalidValues(t *testing.T) {
	for _, value := range []string{"0", "-1", "not-a-number"} {
		t.Run(value, func(t *testing.T) {
			isolateIdentityEnv(t)
			t.Setenv("MAX_ACTIVE_SESSIONS", value)

			if _, err := LoadIdentityConfig(); err == nil {
				t.Fatalf("LoadIdentityConfig() with MAX_ACTIVE_SESSIONS=%q succeeded, want error", value)
			}
		})
	}
}
