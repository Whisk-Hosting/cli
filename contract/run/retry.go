package run

import (
	"context"
	"errors"
	"time"
)

type retryable struct{ err error }

func (r retryable) Error() string { return r.err.Error() }
func (r retryable) Unwrap() error { return r.err }

func Retryable(err error) error {
	if err == nil {
		return nil
	}
	return retryable{err}
}

func IsRetryable(err error) bool {
	var r retryable
	return errors.As(err, &r)
}

func Retry(ctx context.Context, attempts int, fn func(context.Context) error) error {
	var err error
	for try := 1; try <= attempts; try++ {
		if err = Safely(ctx, fn); err == nil || !IsRetryable(err) || try == attempts {
			return err
		}
		if ctx.Value(noWaits{}) != nil {
			continue
		}
		select {
		case <-ctx.Done():
			return errors.Join(err, ctx.Err())
		case <-time.After(Backoff(try)):
		}
	}
	return err
}

type noWaits struct{}

func NoWaits(ctx context.Context) context.Context { return context.WithValue(ctx, noWaits{}, true) }

func Idle(ctx context.Context, quiet time.Duration) (context.Context, func(), context.CancelFunc) {
	ctx, cancel := context.WithCancelCause(ctx)
	timer := time.AfterFunc(quiet, func() { cancel(ErrQuiet) })
	touch := func() { timer.Reset(quiet) }
	return ctx, touch, func() { timer.Stop(); cancel(context.Canceled) }
}

var ErrQuiet = errors.New("the stream went quiet")
