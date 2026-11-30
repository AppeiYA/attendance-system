package testutil

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// ResolveMigrationsPath finds a migrations directory relative to the current
// working directory or any parent, so tests can run from nested packages.
func ResolveMigrationsPath(migrationsPath string) (string, error) {
	if migrationsPath == "" {
		return "", fmt.Errorf("migrations path is empty")
	}

	candidates := []string{migrationsPath}
	if !filepath.IsAbs(migrationsPath) {
		workingDirectory, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("get working directory: %w", err)
		}

		for directory := workingDirectory; ; directory = filepath.Dir(directory) {
			candidates = append(candidates, filepath.Join(directory, migrationsPath))
			parent := filepath.Dir(directory)
			if parent == directory {
				break
			}
		}
	}

	for _, candidate := range candidates {
		absolutePath, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		if info, err := os.Stat(absolutePath); err == nil && info.IsDir() {
			return absolutePath, nil
		}
	}

	return "", fmt.Errorf("migrations directory not found: %s", migrationsPath)
}

// RunMigrations applies the SQL migrations in migrationsPath using the
// privileged DSN. Integration fixtures live under tests/integrations so they
// are never applied by the application's own migrations command.
func RunMigrations(dsn, migrationsPath string) (err error) {
	absPath, err := ResolveMigrationsPath(migrationsPath)
	if err != nil {
		return fmt.Errorf("resolve migrations path: %w", err)
	}

	sourceURL := (&url.URL{
		Scheme: "file",
		Path:   absPath,
	}).String()

	m, err := migrate.New(sourceURL, dsn)
	if err != nil {
		return fmt.Errorf("initialize migrations: %w", err)
	}
	defer func() {
		sourceErr, databaseErr := m.Close()
		if sourceErr != nil {
			sourceErr = fmt.Errorf("close migration source: %w", sourceErr)
		}
		if databaseErr != nil {
			databaseErr = fmt.Errorf("close migration database: %w", databaseErr)
		}
		err = errors.Join(err, sourceErr, databaseErr)
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
