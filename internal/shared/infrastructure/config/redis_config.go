package config

import (
	"fmt"
	"strings"
	"unicode"
)

type RedisConfig struct {
	Host          string
	Port          string
	Username      string
	Password      string
	DB            int
	TLS           bool
	TLSCACert     string
	TLSServerName string
	// KeyPrefix is prepended to every key written to Redis. Empty by default.
	KeyPrefix string
}

// loadKeyPrefix reads an optional key prefix and rejects control characters,
// which could otherwise be used to smuggle a different key past validation.
func loadKeyPrefix(variable string) (string, error) {
	prefix := getEnv(variable, "")
	if strings.IndexFunc(prefix, unicode.IsControl) >= 0 {
		return "", fmt.Errorf("environment variable %s contains control characters", variable)
	}
	return prefix, nil
}

func LoadRedisConfig() (*RedisConfig, error) {
	host, err := requireEnv("REDIS_HOST")
	if err != nil {
		return nil, err
	}

	db, err := getIntEnv("REDIS_DB", 0)
	if err != nil {
		return nil, err
	}
	port, err := requireEnv("REDIS_PORT")
	if err != nil {
		return nil, err
	}
	tls, err := getBoolEnv("REDIS_TLS", false)
	if err != nil {
		return nil, err
	}
	keyPrefix, err := loadKeyPrefix("REDIS_KEY_PREFIX")
	if err != nil {
		return nil, err
	}

	caCert := getEnv("REDIS_CA_CERT", "")
	if caCert != "" {
		if err := validateCACert(caCert); err != nil {
			return nil, fmt.Errorf("REDIS_CA_CERT: %w", err)
		}
	}

	return &RedisConfig{
		Host:          host,
		Port:          port,
		Username:      getEnv("REDIS_USERNAME", ""),
		Password:      getEnv("REDIS_PASSWORD", ""),
		DB:            db,
		TLS:           tls,
		TLSCACert:     caCert,
		TLSServerName: getEnv("REDIS_TLS_SERVER_NAME", host),
		KeyPrefix:     keyPrefix,
	}, nil
}

func LoadTestRedisConfig() (*RedisConfig, error) {
	host, err := requireEnv("TEST_REDIS_HOST")
	if err != nil {
		return nil, err
	}

	db, err := getIntEnv("TEST_REDIS_DB", 1)
	if err != nil {
		return nil, err
	}
	port, err := requireEnv("TEST_REDIS_PORT")
	if err != nil {
		return nil, err
	}
	tls, err := getBoolEnv("TEST_REDIS_TLS", false)
	if err != nil {
		return nil, err
	}
	keyPrefix, err := loadKeyPrefix("TEST_REDIS_KEY_PREFIX")
	if err != nil {
		return nil, err
	}

	caCert := getEnv("TEST_REDIS_CA_CERT", "")
	if caCert != "" {
		if err := validateCACert(caCert); err != nil {
			return nil, fmt.Errorf("TEST_REDIS_CA_CERT: %w", err)
		}
	}

	return &RedisConfig{
		Host:          host,
		Port:          port,
		Username:      getEnv("TEST_REDIS_USERNAME", ""),
		Password:      getEnv("TEST_REDIS_PASSWORD", ""),
		DB:            db,
		TLS:           tls,
		TLSCACert:     caCert,
		TLSServerName: getEnv("TEST_REDIS_TLS_SERVER_NAME", host),
		KeyPrefix:     keyPrefix,
	}, nil
}
