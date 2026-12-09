package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/jmoiron/sqlx"

	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	up := flag.Bool("up", false, "Migrate up")
	down := flag.Bool("down", false, "Migrate down (1 step)")
	reset := flag.Bool("reset", false, "Reset migration state (force to -1)")
	forceVersion := flag.Int("force", -999, "Force a specific migration version (clears dirty state)")
	seed := flag.Bool("seed", false, "Run seed files from ./seeds directory")
	seedFile := flag.String("seed-file", "", "Run a specific seed file")
	flag.Parse()

	// Migrations only need the database, so they deliberately skip the full
	// config (which also requires credentials such as the email API key).
	dbConfig, err := config.LoadDBConfig()
	if err != nil {
		log.Fatalf("Failed to load database config: %v", err)
	}

	dsn := dbConfig.ConnectionDSN()
	if !*seed && *seedFile == "" {
		appRole, err := config.LoadAppDBUser()
		if err != nil {
			log.Fatalf("Failed to load application database role: %v", err)
		}
		dsn, err = withAppRole(dsn, appRole)
		if err != nil {
			log.Fatalf("Failed to configure application database role: %v", err)
		}
	}

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Handle seed actions (no migrator needed)
	if *seed || *seedFile != "" {
		if *seedFile != "" {
			runSeedFile(db, *seedFile)
		} else {
			runAllSeeds(db, "seeds")
		}
		return
	}

	// Migration actions
	driver, err := migratepostgres.WithInstance(db.DB, &migratepostgres.Config{
		DatabaseName: dbConfig.Name,
	})
	if err != nil {
		log.Fatal(err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		dbConfig.Name,
		driver,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		srcErr, dbErr := m.Close()
		if srcErr != nil {
			log.Printf("Warning: source close error: %v", srcErr)
		}
		if dbErr != nil {
			log.Printf("Warning: db close error: %v", dbErr)
		}
	}()

	switch {
	case *up:
		log.Println("Running UP migrations...")
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("UP failed: %v", err)
		}
		log.Println("Database is up to date!")

	case *down:
		log.Println("Running DOWN migration (reverting 1 step)...")
		if err := m.Steps(-1); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("DOWN failed: %v", err)
		}
		log.Println("Successfully reverted 1 migration!")

	case *reset:
		log.Println("Resetting migration state...")
		if err := m.Force(-1); err != nil {
			log.Fatalf("Reset failed: %v", err)
		}
		log.Println("Reset successful! You can now run --up again.")

	case *forceVersion != -999:
		log.Printf("Forcing version %d...", *forceVersion)
		if err := m.Force(*forceVersion); err != nil {
			log.Fatalf("Force failed: %v", err)
		}
		log.Println("Force successful! You can now run --up again.")

	default:
		log.Fatal("No action specified. Use --up, --down, --seed, or --force <version>")
	}
}

var roleNameRe = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

// withAppRole appends the configured runtime role as a PostgreSQL startup
// option for every connection opened from this DSN.
func withAppRole(dsn, role string) (string, error) {
	if !roleNameRe.MatchString(role) {
		return "", fmt.Errorf("invalid APP_DB_USER %q", role)
	}
	return dsn + " options='-c app.role=" + role + "'", nil
}

func runAllSeeds(db *sqlx.DB, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatalf("Failed to read seeds directory: %v", err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files) // ensures 001_, 002_ ordering

	if len(files) == 0 {
		log.Println("No seed files found.")
		return
	}

	for _, f := range files {
		runSeedFile(db, f)
	}
	log.Println("All seeds completed!")
}

func runSeedFile(db *sqlx.DB, path string) {
	log.Printf("Running seed: %s", path)
	content, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Failed to read seed file %s: %v", path, err)
	}

	tx, err := db.Begin()
	if err != nil {
		log.Fatalf("Failed to begin transaction: %v", err)
	}

	if _, err := tx.Exec(string(content)); err != nil {
		tx.Rollback()
		log.Fatalf("Seed %s failed (rolled back): %v", path, err)
	}

	if err := tx.Commit(); err != nil {
		log.Fatalf("Failed to commit seed %s: %v", path, err)
	}

	fmt.Printf("  ✓ %s\n", filepath.Base(path))
}
