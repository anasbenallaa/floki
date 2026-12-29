package mobileauth

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/rate"
)

// lockout stops sign-ins after too many failures, for longer each time it happens again within a day.
type lockout struct {
	key      string
	failures int64
}

var lockouts = []time.Duration{15 * time.Minute, time.Hour, 24 * time.Hour}

func (l lockout) check(ctx context.Context) error {
	wait, locked, err := cache.Get[int64](ctx, l.key+":locked")
	if err != nil {
		return err
	}
	if locked {
		return &rate.TooManyAttemptsError{Limit: int(l.failures), RetryAfter: time.Duration(wait)}
	}

	return nil
}

func (l lockout) fail(ctx context.Context) error {
	count, err := cache.IncrementOrAdd(ctx, l.key+":failures", 1, time.Hour)
	if err != nil || count < l.failures {
		return err
	}
	strikes, err := cache.IncrementOrAdd(ctx, l.key+":strikes", 1, 48*time.Hour)
	if err != nil {
		return err
	}
	wait := lockouts[min(int(strikes), len(lockouts))-1]
	if err := cache.Put(ctx, l.key+":locked", int64(wait), wait); err != nil {
		return err
	}

	return cache.Forget(ctx, l.key+":failures")
}

func (l lockout) clear(ctx context.Context) error {
	if err := cache.Forget(ctx, l.key+":failures"); err != nil {
		return err
	}

	return cache.Forget(ctx, l.key+":strikes")
}
