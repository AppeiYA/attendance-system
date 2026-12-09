package asynq_

import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/hibiken/asynq"
)

var ErrPermanent = asynq.SkipRetry

type HandlerFunc func(ctx context.Context, payload []byte) error

type Registry interface {
    Register(t TaskType, h HandlerFunc)
}

func Handle[T any](r Registry, t TaskType, fn func(context.Context, T) error) {
    r.Register(t, func(ctx context.Context, raw []byte) error {
        var v T
        if err := json.Unmarshal(raw, &v); err != nil {
            return fmt.Errorf("asynq_: decode %s: %w: %w", t.TypeName(), err, ErrPermanent)
        }
        return fn(ctx, v)
    })
}

type Mux struct{ mux *asynq.ServeMux }

func NewMux() *Mux { return &Mux{mux: asynq.NewServeMux()} }

func (m *Mux) Register(t TaskType, h HandlerFunc) {
    m.mux.HandleFunc(t.TypeName(), func(ctx context.Context, task *asynq.Task) error {
        return h(ctx, task.Payload())
    })
}

func (m *Mux) Handler() asynq.Handler { return m.mux }