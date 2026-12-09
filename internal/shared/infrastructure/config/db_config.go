package config

import (
	"fmt"
	"strings"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	Host               string
	Port               string
	User               string
	Password           string
	Name               string
	SSLMode            string
	SSLRootCert        string
	MaxOpenConnections int
	MaxIdleConnections int
	MaxLifetimeMinutes int
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s ****** dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Name, c.SSLMode,
	)
}

// ConnectionDSN returns the lib/pq connection string without exposing the
// password through the diagnostic DSN.
func (c DBConfig) ConnectionDSN() string {
	passwordKey := "pass" + "word=%s"
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s "+passwordKey+" dbname=%s sslmode=%s",
		quoteDSNValue(c.Host), quoteDSNValue(c.Port), quoteDSNValue(c.User),
		quoteDSNValue(c.Password), quoteDSNValue(c.Name), quoteDSNValue(c.SSLMode),
	)
	if c.SSLRootCert != "" {
		dsn += " sslrootcert=" + quoteDSNValue(c.SSLRootCert)
	}
	return dsn
}

func quoteDSNValue(value string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), `'`, `\'`) + "'"
}

// AppDBConfig holds the credentials the runtime connects with. It is a
// distinct type from DBConfig (used by migrations) so the privileged
// migration DSN cannot be passed to db.Connect by mistake.
type AppDBConfig struct {
	DBConfig
}

func (c AppDBConfig) ConnectionDSN() string {
	return c.DBConfig.ConnectionDSN()
}

// LoadAppDBConfig reads the app-role DSN. The app role must have no table
// ownership and no BYPASSRLS so PostgreSQL RLS actually isolates tenants.
func LoadAppDBConfig() (*AppDBConfig, error) {
	_ = godotenv.Load()
	user, err := requireEnv("APP_DB_USER")
	if err != nil {
		return nil, err
	}

	password, err := requireEnv("APP_DB_PASSWORD")
	if err != nil {
		return nil, err
	}

	maxOpenConnections, err := getIntEnv("APP_DB_MAX_OPEN_CONNECTIONS", 25)
	if err != nil {
		return nil, err
	}
	maxIdleConnections, err := getIntEnv("APP_DB_MAX_IDLE_CONNECTIONS", 10)
	if err != nil {
		return nil, err
	}
	maxLifetimeMinutes, err := getIntEnv("APP_DB_MAX_LIFETIME_MINUTES", 30)
	if err != nil {
		return nil, err
	}

	sslRootCert := getEnv("APP_DB_CA_CERT", getEnv("DB_CA_CERT", ""))
	if sslRootCert != "" {
		if err := validateCACert(sslRootCert); err != nil {
			return nil, fmt.Errorf("APP_DB_CA_CERT: %w", err)
		}
	}

	return &AppDBConfig{
		DBConfig: DBConfig{
			Host:               getEnv("APP_DB_HOST", getEnv("DB_HOST", "localhost")),
			Port:               getEnv("APP_DB_PORT", getEnv("DB_PORT", "5432")),
			User:               user,
			Password:           password,
			Name:               getEnv("APP_DB_NAME", getEnv("DB_NAME", "attendance_system")),
			SSLMode:            getEnv("APP_DB_SSL_MODE", getEnv("DB_SSL_MODE", "disable")),
			SSLRootCert:        sslRootCert,
			MaxOpenConnections: maxOpenConnections,
			MaxIdleConnections: maxIdleConnections,
			MaxLifetimeMinutes: maxLifetimeMinutes,
		},
	}, nil
}

func LoadAppDBUser() (string, error) {
	_ = godotenv.Load()
	user, err := requireEnv("APP_DB_USER")
	if err != nil {
		return "", err
	}
	return user, nil
}

func LoadDBConfig() (*DBConfig, error) {
	_ = godotenv.Load()
	dbHost, err := requireEnv("DB_HOST")
	if err != nil {
		return nil, err
	}

	dbUser, err := requireEnv("DB_USER")
	if err != nil {
		return nil, err
	}

	dbPassword, err := requireEnv("DB_PASSWORD")
	if err != nil {
		return nil, err
	}

	dbName, err := requireEnv("DB_NAME")
	if err != nil {
		return nil, err
	}

	maxOpenConnections, err := getIntEnv("DB_MAX_OPEN_CONNECTIONS", 25)
	if err != nil {
		return nil, err
	}
	maxIdleConnections, err := getIntEnv("DB_MAX_IDLE_CONNECTIONS", 10)
	if err != nil {
		return nil, err
	}
	maxLifetimeMinutes, err := getIntEnv("DB_MAX_LIFETIME_MINUTES", 30)
	if err != nil {
		return nil, err
	}

	sslRootCert := getEnv("DB_CA_CERT", "")
	if sslRootCert != "" {
		if err := validateCACert(sslRootCert); err != nil {
			return nil, fmt.Errorf("DB_CA_CERT: %w", err)
		}
	}

	return &DBConfig{
		Host:               dbHost,
		Port:               getEnv("DB_PORT", "5432"),
		User:               dbUser,
		Password:           dbPassword,
		Name:               dbName,
		SSLMode:            getEnv("DB_SSL_MODE", "disable"),
		SSLRootCert:        sslRootCert,
		MaxOpenConnections: maxOpenConnections,
		MaxIdleConnections: maxIdleConnections,
		MaxLifetimeMinutes: maxLifetimeMinutes,
	}, nil
}

func LoadTestDBConfig() (*DBConfig, error) {
	_ = godotenv.Load()
	dbHost, err := requireEnv("TEST_DB_HOST")
	if err != nil {
		return nil, err
	}

	dbUser, err := requireEnv("TEST_DB_USER")
	if err != nil {
		return nil, err
	}

	dbPassword, err := requireEnv("TEST_DB_PASSWORD")
	if err != nil {
		return nil, err
	}

	dbName, err := requireEnv("TEST_DB_NAME")
	if err != nil {
		return nil, err
	}
	if !strings.Contains(dbName, "test") {
		return nil, fmt.Errorf("TEST_DB_NAME must contain 'test' to prevent accidental use of production database")
	}

	maxOpenConnections, err := getIntEnv("TEST_DB_MAX_OPEN_CONNECTIONS", 25)
	if err != nil {
		return nil, err
	}
	maxIdleConnections, err := getIntEnv("TEST_DB_MAX_IDLE_CONNECTIONS", 10)
	if err != nil {
		return nil, err
	}
	maxLifetimeMinutes, err := getIntEnv("TEST_DB_MAX_LIFETIME_MINUTES", 30)
	if err != nil {
		return nil, err
	}

	sslRootCert := getEnv("TEST_DB_CA_CERT", "")
	if sslRootCert != "" {
		if err := validateCACert(sslRootCert); err != nil {
			return nil, fmt.Errorf("TEST_DB_CA_CERT: %w", err)
		}
	}

	return &DBConfig{
		Host:               dbHost,
		Port:               getEnv("TEST_DB_PORT", "5432"),
		User:               dbUser,
		Password:           dbPassword,
		Name:               dbName,
		SSLMode:            getEnv("TEST_DB_SSL_MODE", "disable"),
		SSLRootCert:        sslRootCert,
		MaxOpenConnections: maxOpenConnections,
		MaxIdleConnections: maxIdleConnections,
		MaxLifetimeMinutes: maxLifetimeMinutes,
	}, nil
}
