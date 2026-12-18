package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	employeepostgres "github.com/AppeiYA/attendance-system/internal/employee/adapters/out/postgres"
	employeeusecase "github.com/AppeiYA/attendance-system/internal/employee/usecase"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/logger"
	"github.com/AppeiYA/attendance-system/internal/worker"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker stopped", slog.String("error.message", err.Error()))
		os.Exit(1)
	}
}

func run() (runErr error) {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logger.New(logger.Options{
		Level:          cfg.Log.Level,
		Format:         cfg.Log.Format,
		AddSource:      cfg.Log.AddSource,
		ServiceName:    cfg.Telemetry.ServiceName,
		Environment:    string(cfg.App.Env),
		ServiceVersion: "dev",
	})
	logger.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	database, err := appdb.Connect(cfg.AppDB)
	if err != nil {
		return fmt.Errorf("worker: connect application database: %w", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("worker: close application database: %w", err))
		}
	}()

	repository := employeepostgres.NewInvitationRepository(
		appdb.NewRepository(database),
		appdb.NewGlobalRepository(database),
	)
	deliveryStatus, err := employeeusecase.NewInvitationDeliveryStatusUseCase(
		repository,
		appdb.NewTransactionManager(database),
	)
	if err != nil {
		return err
	}

	registrars, err := worker.DefaultRegistrars(cfg, log, deliveryStatus)
	if err != nil {
		return err
	}

	return worker.Run(ctx, cfg, log, worker.Options{Registrars: registrars})
}
