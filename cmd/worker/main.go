package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/logger"
	"github.com/AppeiYA/attendance-system/internal/worker"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker stopped", slog.String("error.message", err.Error()))
		os.Exit(1)
	}
}

func run() error {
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

	registrars, err := worker.DefaultRegistrars(cfg, log)
	if err != nil {
		return err
	}

	return worker.Run(ctx, cfg, log, worker.Options{Registrars: registrars})
}
