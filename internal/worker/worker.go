package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/hibiken/asynq"

	asynq_ "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/asynq"
	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
	sharedredis "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/redis"
)

// Registrar registers a domain's background task handlers on the worker's
// shared Asynq registry.
type Registrar interface {
	Register(r asynq_.Registry)
}

// RegistrarFunc adapts a function to Registrar.
type RegistrarFunc func(r asynq_.Registry)

// Register calls f(r).
func (f RegistrarFunc) Register(r asynq_.Registry) {
	f(r)
}

// Options configures the domain task handlers mounted on the worker.
type Options struct {
	Registrars []Registrar
}

// Worker composes and runs registered domain task handlers on one Asynq server.
type Worker struct {
	redis     *sharedredis.Redis
	server    *asynq.Server
	mux       *asynq_.Mux
	mu        sync.Mutex
	started   bool
	stopOnce  sync.Once
	closeOnce sync.Once
	closeErr  error
}

// New connects the worker to Redis and mounts each domain's task handlers.
func New(cfg *config.Config, logger *slog.Logger, options ...Options) (*Worker, error) {
	if cfg == nil {
		return nil, fmt.Errorf("worker: config is required")
	}
	if logger == nil {
		logger = slog.Default()
	}

	var opts Options
	if len(options) > 0 {
		opts = options[0]
	}

	redisClient, err := sharedredis.Connect(cfg.Redis)
	if err != nil {
		return nil, fmt.Errorf("worker: connect Redis: %w", err)
	}

	queue := asynq_.QueueName(cfg.Worker.Queue)
	concurrency := cfg.Worker.Concurrency
	if concurrency <= 0 {
		concurrency = 10
	}
	shutdownTimeout := cfg.Worker.ShutdownTimeout
	if shutdownTimeout <= 0 {
		shutdownTimeout = 8 * time.Second
	}

	server := asynq.NewServerFromRedisClient(redisClient.Client(), asynq.Config{
		Concurrency:     concurrency,
		Queues:          map[string]int{queue: 1},
		ShutdownTimeout: shutdownTimeout,
		ErrorHandler: asynq.ErrorHandlerFunc(func(
			ctx context.Context,
			task *asynq.Task,
			err error,
		) {
			logger.ErrorContext(ctx, "worker task failed",
				"type", task.Type(),
				"error.message", err.Error())
		}),
	})

	mux := asynq_.NewMux()
	for _, registrar := range opts.Registrars {
		if registrar != nil {
			registrar.Register(mux)
		}
	}

	return &Worker{
		redis:  redisClient,
		server: server,
		mux:    mux,
	}, nil
}

// Start starts the shared server that serves every registered domain handler.
func (w *Worker) Start() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.server.Start(w.mux.Handler()); err != nil {
		return fmt.Errorf("start worker: %w", err)
	}
	w.started = true
	return nil
}

// Stop gracefully stops the Asynq server.
func (w *Worker) Stop() {
	w.stopOnce.Do(func() {
		w.mu.Lock()
		started := w.started
		w.mu.Unlock()

		if started {
			w.server.Shutdown()
		}
	})
}

// Close stops the server and releases its Redis connection.
func (w *Worker) Close() error {
	w.closeOnce.Do(func() {
		w.Stop()
		if err := w.redis.Close(); err != nil {
			w.closeErr = fmt.Errorf("close worker Redis connection: %w", err)
		}
	})
	return w.closeErr
}

// Run builds the worker, serves tasks until ctx is cancelled, and closes it.
func Run(ctx context.Context, cfg *config.Config, logger *slog.Logger, options ...Options) error {
	if logger == nil {
		logger = slog.Default()
	}
	worker, err := New(cfg, logger, options...)
	if err != nil {
		return err
	}
	if err := worker.Start(); err != nil {
		return errors.Join(err, worker.Close())
	}

	queue := cfg.Worker.Queue
	if queue == "" {
		queue = "default"
	}
	logger.Info("worker started", slog.String("queue", queue))
	<-ctx.Done()
	if err := worker.Close(); err != nil {
		return err
	}
	logger.Info("worker stopped")
	return nil
}
