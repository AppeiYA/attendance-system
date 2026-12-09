package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	platformpostgres "github.com/AppeiYA/attendance-system/internal/platform/adapters/out/postgres"
	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
	shareddomain "github.com/AppeiYA/attendance-system/internal/shared/domain"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/generator"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/hasher"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("seed platform admin: %v", err)
	}
}

func run() error {
	emailValue := strings.TrimSpace(os.Getenv("PLATFORM_ADMIN_EMAIL"))
	password := os.Getenv("PLATFORM_ADMIN_PASSWORD")
	name := strings.TrimSpace(os.Getenv("PLATFORM_ADMIN_NAME"))
	if name == "" {
		name = "Platform Admin"
	}
	if emailValue == "" || password == "" {
		return fmt.Errorf("PLATFORM_ADMIN_EMAIL and PLATFORM_ADMIN_PASSWORD are required")
	}

	email, err := shareddomain.NewEmail(emailValue)
	if err != nil {
		return err
	}
	if err := identitydomain.ValidatePassword(password); err != nil {
		return err
	}

	cfg, err := config.LoadAppDBConfig()
	if err != nil {
		return err
	}
	database, err := appdb.Connect(*cfg)
	if err != nil {
		return err
	}
	defer database.Close()

	repository := platformpostgres.NewPlatformUserRepository(
		appdb.NewGlobalRepository(database),
	)

	hash, err := hasher.NewPasswordHasher().HashPassword(password)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	existing, err := repository.GetByEmail(ctx, email.Value())
	switch {
	case err == nil:
		if err := existing.SetPasswordHash(hash); err != nil {
			return err
		}
		if err := existing.UpdateName(name); err != nil {
			return err
		}
		existing.Activate()
		if err := repository.Update(ctx, existing); err != nil {
			return err
		}
		fmt.Printf("updated platform admin %s (%s)\n", existing.ID(), email.Value())
		return nil
	case errors.Is(err, platformout.ErrPlatformUserNotFound):
		id, err := (&generator.IDGenerator{}).GenerateID(
			shareddomain.PlatformUserIDPrefix,
		)
		if err != nil {
			return err
		}
		user, err := platformdomain.NewPlatformUser(id, email, name, hash)
		if err != nil {
			return err
		}
		if err := repository.Save(ctx, user); err != nil {
			return err
		}
		fmt.Printf("created platform admin %s (%s)\n", user.ID(), email.Value())
		return nil
	default:
		return err
	}
}
