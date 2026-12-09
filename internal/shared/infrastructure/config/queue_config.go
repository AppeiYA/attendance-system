package config

import (
	"fmt"
	"time"
)

// QueueConfig configures an asynq queue: how many tasks run in parallel, which
// queue is drained, and how tasks behave on retry, timeout and shutdown.
type QueueConfig struct {
	Concurrency     int
	Queue           string
	TaskMaxRetry    int
	TaskTimeout     time.Duration
	ShutdownTimeout time.Duration
}

// LoadQueueConfig loads the queue settings from the WORKER_* environment
// variables. The defaults keep a single queue running out of the box.
func LoadQueueConfig() (*QueueConfig, error) {
	concurrency, err := getIntEnv("WORKER_CONCURRENCY", 10)
	if err != nil {
		return nil, err
	}

	taskMaxRetry, err := getIntEnv("WORKER_TASK_MAX_RETRY", 5)
	if err != nil {
		return nil, err
	}

	taskTimeout, err := getTimeDurationEnv("WORKER_TASK_TIMEOUT", 30*time.Second)
	if err != nil {
		return nil, err
	}

	shutdownTimeout, err := getTimeDurationEnv("WORKER_SHUTDOWN_TIMEOUT", 8*time.Second)
	if err != nil {
		return nil, err
	}

	if concurrency <= 0 {
		return nil, fmt.Errorf("WORKER_CONCURRENCY must be positive")
	}
	if taskMaxRetry < 0 {
		return nil, fmt.Errorf("WORKER_TASK_MAX_RETRY must not be negative")
	}
	if taskTimeout <= 0 {
		return nil, fmt.Errorf("WORKER_TASK_TIMEOUT must be positive")
	}
	if shutdownTimeout <= 0 {
		return nil, fmt.Errorf("WORKER_SHUTDOWN_TIMEOUT must be positive")
	}

	return &QueueConfig{
		Concurrency:     concurrency,
		Queue:           getEnv("WORKER_QUEUE", "default"),
		TaskMaxRetry:    taskMaxRetry,
		TaskTimeout:     taskTimeout,
		ShutdownTimeout: shutdownTimeout,
	}, nil
}
