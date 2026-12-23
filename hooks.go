package main

import (
	"context"
	"sync"
	"time"
)

type Hook struct {
	Name     string
	Interval time.Duration
	Fn       func(ctx context.Context) error
}

type Runner struct {
	hooks  []Hook
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewRunner(hooks ...Hook) *Runner {
	return &Runner{hooks: hooks}
}

func (r *Runner) Start(ctx context.Context) {
	ctx, r.cancel = context.WithCancel(ctx)

	for _, h := range r.hooks {
		r.wg.Add(1)
		go func(h Hook) {
			defer r.wg.Done()
			ticker := time.NewTicker(h.Interval)
			defer ticker.Stop()

			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					_ = h.Fn(ctx)
				}
			}
		}(h)
	}
}

func (r *Runner) Stop() {
	if r.cancel != nil {
		r.cancel()
	}
	r.wg.Wait()
}
