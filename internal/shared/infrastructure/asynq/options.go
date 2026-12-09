package asynq_

import (
    "time"

    "github.com/hibiken/asynq"
)

type enqueueOptions struct {
    delay     time.Duration
    processAt time.Time
    uniqueFor time.Duration
    maxRetry  *int
    timeout   time.Duration
}

// Option customises a single Enqueue call.
type Option func(*enqueueOptions)

func WithDelay(d time.Duration) Option       { return func(o *enqueueOptions) { o.delay = d } }
func WithProcessAt(t time.Time) Option       { return func(o *enqueueOptions) { o.processAt = t } }
func WithUniqueFor(d time.Duration) Option  { return func(o *enqueueOptions) { o.uniqueFor = d } }
func WithTimeout(d time.Duration) Option     { return func(o *enqueueOptions) { o.timeout = d } }
func WithMaxRetry(n int) Option              { return func(o *enqueueOptions) { o.maxRetry = &n } }

// toAsynq overlays per-call options on the queue defaults.
func (o enqueueOptions) toAsynq(base []asynq.Option) []asynq.Option {
    opts := base
    if o.maxRetry != nil {
        opts = append(opts, asynq.MaxRetry(*o.maxRetry))
    }
    if o.timeout > 0 {
        opts = append(opts, asynq.Timeout(o.timeout))
    }
    if !o.processAt.IsZero() {
        opts = append(opts, asynq.ProcessAt(o.processAt))
    } else if o.delay > 0 {
        opts = append(opts, asynq.ProcessIn(o.delay))
    }
    if o.uniqueFor > 0 {
        opts = append(opts, asynq.Unique(o.uniqueFor))
    }
    return opts
}