package guide

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/marquiz/mythtv-webui/internal/mythtv"
)

// cached is a value that is reloaded periodically. If a reload fails, the
// last value is kept and marked stale, and the reload is retried sooner.
type cached[T any] struct {
	name     string
	load     func(context.Context) (T, error)
	interval time.Duration
	retry    time.Duration
	now      func() time.Time

	// loading makes loads run one at a time, so that a slow load cannot
	// overwrite the result of a later one.
	loading sync.Mutex

	mu        sync.RWMutex
	value     T
	loaded    bool
	updatedAt time.Time
	stale     bool
	// err is from the last load, if it failed.
	err error
}

// get returns the value, its freshness, and false if nothing is loaded yet.
func (c *cached[T]) get() (T, Freshness, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.value, Freshness{UpdatedAt: c.updatedAt, Stale: c.stale}, c.loaded
}

// notLoaded returns the error to give while nothing is loaded. A refused
// login is told as such, as waiting does not help.
func (c *cached[T]) notLoaded() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if kind, ok := mythtv.KindOf(c.err); ok && kind == mythtv.ErrLogin {
		return c.err
	}
	return ErrNotLoaded
}

// refresh loads the value now with the given load function.
func (c *cached[T]) refresh(ctx context.Context, load func(context.Context) (T, error)) error {
	c.loading.Lock()
	defer c.loading.Unlock()
	v, err := load(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.err = err
	if err != nil {
		c.stale = c.loaded
		slog.Warn("refresh failed", "data", c.name, "error", err)
		return err
	}
	c.value = v
	c.loaded = true
	c.updatedAt = c.now().UTC()
	c.stale = false
	return nil
}

// run reloads the value until ctx is cancelled, starting immediately.
func (c *cached[T]) run(ctx context.Context) {
	for {
		wait := c.interval
		if err := c.refresh(ctx, c.load); err != nil {
			wait = c.retry
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
