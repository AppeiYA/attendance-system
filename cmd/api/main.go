// Command api starts the attendance-system HTTP server.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AppeiYA/attendance-system/internal/app"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/logger"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/telemetry"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", slog.String("error.message", err.Error()))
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

	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer stop()

	tel := telemetry.NewTelemetry("attendance-api", cfg.Telemetry)
	shutdownTelemetry, err := tel.Setup(ctx)
	if err != nil {
		return err
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := shutdownTelemetry(shutdownCtx); err != nil {
			log.Error("shutdown telemetry", slog.String("error.message", err.Error()))
		}
	}()

	application, err := app.New(ctx, cfg, log)
	if err != nil {
		return err
	}
	defer func() {
		if err := application.Close(); err != nil {
			log.Error("close application", slog.String("error.message", err.Error()))
		}
	}()

	return application.Run(ctx)
}
