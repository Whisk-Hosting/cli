//purity:shell

package run

import (
	"context"
	"time"
)

func Every(ctx context.Context, name string, every, timeout time.Duration, fn func(context.Context) error, opts ...Option) {
	EveryOf(ctx, name, constant(every), constant(timeout), fn, opts...)
}

func EveryOf(ctx context.Context, name string, every, timeout func() time.Duration, fn func(context.Context) error, opts ...Option) {
	first := optionsOf(opts).now && ctx.Err() == nil
	if first {
		round(ctx, name, every(), timeout(), fn)
	}
	rounds(ctx, name, every, timeout, fn)
}

func EveryInBackground(ctx context.Context, name string, every, timeout time.Duration, fn func(context.Context) error, opts ...Option) {
	go Every(ctx, name, every, timeout, fn, opts...)
}

func EveryOfInBackground(ctx context.Context, name string, every, timeout func() time.Duration, fn func(context.Context) error, opts ...Option) {
	go EveryOf(ctx, name, every, timeout, fn, opts...)
}

func WithRoundBook(ctx context.Context, b *RoundBook) context.Context {
	return context.WithValue(ctx, bookKey{}, b)
}

func bookIn(ctx context.Context) *RoundBook {
	b, _ := ctx.Value(bookKey{}).(*RoundBook)
	return b
}

func rounds(ctx context.Context, name string, every, timeout func() time.Duration, fn func(context.Context) error) {
	for {
		t := time.NewTimer(atLeastSecond(every()))
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
			round(ctx, name, every(), timeout(), fn)
		}
	}
}

func round(ctx context.Context, name string, every, timeout time.Duration, fn func(context.Context) error) {
	err := once(ctx, name, timeout, fn)
	stopped := ctx.Err() != nil
	if stopped {
		return
	}
	bookIn(ctx).Record(Round{Name: name, Every: every, Timeout: timeout, Last: time.Now(), Err: err})
}

func (b *RoundBook) Record(r Round) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.byName[r.Name] = nextRound(b.byName[r.Name], r.Name, r.Every, r.Timeout, r.Last, r.Err)
}

func (b *RoundBook) All() []Round {
	b.mu.Lock()
	defer b.mu.Unlock()
	return sortedRounds(b.byName)
}
