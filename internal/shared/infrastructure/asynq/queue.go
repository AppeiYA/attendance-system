package asynq_

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"

	"github.com/AppeiYA/attendance-system/internal/shared/infrastructure/config"
)

const (
    DefaultQueue    = "default"
    DefaultMaxRetry = 5
    DefaultTimeout  = 30 * time.Second
)

func QueueName(configured string) string {
    if configured == "" {
        return DefaultQueue
    }
    return configured
}

type AsynqQueue struct {
	client   *asynq.Client
	queue    string
	maxRetry int
	timeout  time.Duration
}

func NewAsynqQueue(client *asynq.Client, cfg config.QueueConfig) *AsynqQueue {
    maxRetry := cfg.TaskMaxRetry
    if maxRetry <= 0 {
        maxRetry = DefaultMaxRetry
    }
    timeout := cfg.TaskTimeout
    if timeout <= 0 {
        timeout = DefaultTimeout
    }
    return &AsynqQueue{
        client:   client,
        queue:    QueueName(cfg.Queue),
        maxRetry: maxRetry,
        timeout:  timeout,
    }
}

func (q *AsynqQueue) Queue() string { return q.queue }

func (q *AsynqQueue) Enqueue(ctx context.Context, t TaskType, payload any, opts ...Option) error {
    if q == nil || q.client == nil {
        return fmt.Errorf("asynq_: queue is not configured")
    }
    if err := t.Validate(); err != nil {
        return err
    }
    b, err := json.Marshal(payload)
    if err != nil {
        return fmt.Errorf("asynq_: marshal %s: %w", t.TypeName(), err)
    }

    var o enqueueOptions
    for _, apply := range opts {
        apply(&o)
    }
    base := []asynq.Option{
        asynq.Queue(q.queue),
        asynq.MaxRetry(q.maxRetry),
        asynq.Timeout(q.timeout),
    }
    if _, err := q.client.EnqueueContext(ctx, asynq.NewTask(t.TypeName(), b), o.toAsynq(base)...); err != nil {
        return fmt.Errorf("asynq_: enqueue %s: %w", t.TypeName(), err)
    }
    return nil
}
