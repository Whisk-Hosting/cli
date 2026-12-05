package run

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

type Reporter func(name string, err error)

var reporter atomic.Pointer[Reporter]

func SetReporter(r Reporter) { reporter.Store(&r) }

func Report(name string, err error) {
	if err == nil {
		return
	}
	if r := reporter.Load(); r != nil && *r != nil {
		(*r)(name, err)
	}
}

type Panic struct {
	Value any
	Stack string
}

func (p Panic) Error() string { return fmt.Sprintf("panic: %v", p.Value) }

func Safely(ctx context.Context, fn func(context.Context) error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = Panic{Value: r, Stack: string(debug.Stack())}
		}
	}()
	return fn(ctx)
}

func once(ctx context.Context, name string, timeout time.Duration, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	err := Safely(ctx, fn)
	if err != nil && !errors.Is(context.Cause(ctx), context.Canceled) {
		Report(name, err)
	}
	return err
}

type Option func(*options)

type options struct{ now bool }

func Now() Option { return func(o *options) { o.now = true } }

func Every(ctx context.Context, name string, every, timeout time.Duration, fn func(context.Context) error, opts ...Option) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	if o.now && ctx.Err() == nil {
		_ = once(ctx, name, timeout, fn)
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = once(ctx, name, timeout, fn)
		}
	}
}

func EveryOf(ctx context.Context, name string, every, timeout func() time.Duration, fn func(context.Context) error, opts ...Option) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	if o.now && ctx.Err() == nil {
		_ = once(ctx, name, timeout(), fn)
	}
	for {
		wait := every()
		if wait <= 0 {
			wait = time.Second
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
			_ = once(ctx, name, timeout(), fn)
		}
	}
}

func EveryInBackground(ctx context.Context, name string, every, timeout time.Duration, fn func(context.Context) error, opts ...Option) {
	go Every(ctx, name, every, timeout, fn, opts...)
}

func EveryOfInBackground(ctx context.Context, name string, every, timeout func() time.Duration, fn func(context.Context) error, opts ...Option) {
	go EveryOf(ctx, name, every, timeout, fn, opts...)
}

func Backoff(failures int) time.Duration {
	if failures < 1 {
		return 0
	}
	d := time.Second << min(failures-1, 6)
	return min(d, time.Minute)
}

const healthy = time.Minute

func Go(ctx context.Context, name string, fn func(context.Context) error) {
	go loop(ctx, name, fn, time.After)
}

func loop(ctx context.Context, name string, fn func(context.Context) error, after func(time.Duration) <-chan time.Time) {
	failures := 0
	for ctx.Err() == nil {
		start := time.Now()
		err := Safely(ctx, fn)
		if err == nil || ctx.Err() != nil {
			return
		}
		Report(name, err)
		if time.Since(start) >= healthy {
			failures = 0
		}
		failures++
		select {
		case <-ctx.Done():
			return
		case <-after(Backoff(failures)):
		}
	}
}

func Detach(ctx context.Context, name string, timeout time.Duration, fn func(context.Context) error) {
	ctx = context.WithoutCancel(ctx)
	go func() { _ = once(ctx, name, timeout, fn) }()
}

func Spawn(ctx context.Context, name string, fn func(context.Context) error) {
	go func() {
		if err := Safely(ctx, fn); err != nil && ctx.Err() == nil {
			Report(name, err)
		}
	}()
}

func All(ctx context.Context, fns ...func(context.Context) error) error {
	errs := make([]error, len(fns))
	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = Safely(ctx, fn)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func Each[T any](ctx context.Context, limit int, items []T, fn func(context.Context, T) error) error {
	if limit < 1 {
		limit = 1
	}
	errs := make([]error, len(items))
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, item := range items {
		slots <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			errs[i] = Safely(ctx, func(ctx context.Context) error { return fn(ctx, item) })
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func Ticker(every time.Duration) *time.Ticker { return time.NewTicker(every) }
