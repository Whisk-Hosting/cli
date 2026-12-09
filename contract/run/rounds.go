package run

import (
	"errors"
	"maps"
	"slices"
	"sync"
	"time"
)

type Option func(options) options

type options struct{ now bool }

func Now() Option { return func(options) options { return options{now: true} } }

func optionsOf(opts []Option) options {
	return foldOptions(opts, options{})
}

func foldOptions(opts []Option, o options) options {
	if len(opts) == 0 {
		return o
	}
	return foldOptions(opts[1:], opts[0](o))
}

func constant(d time.Duration) func() time.Duration { return func() time.Duration { return d } }

func atLeastSecond(d time.Duration) time.Duration {
	if d <= 0 {
		return time.Second
	}
	return d
}

type Logged struct{ Err error }

func (l Logged) Error() string { return l.Err.Error() }

func (l Logged) Unwrap() error { return l.Err }

func Quiet(err error) error {
	if err == nil {
		return nil
	}
	return Logged{Err: err}
}

func IsLogged(err error) bool {
	var l Logged
	return errors.As(err, &l)
}

type Round struct {
	Name     string
	Every    time.Duration
	Timeout  time.Duration
	Last     time.Time
	LastOK   time.Time
	Failures int
	Err      error
}

type bookKey struct{}

type RoundBook struct {
	mu     sync.Mutex
	byName map[string]Round
}

func NewRoundBook() *RoundBook { return &RoundBook{byName: map[string]Round{}} }

func nextRound(prev Round, name string, every, timeout time.Duration, at time.Time, err error) Round {
	if err == nil {
		return Round{Name: name, Every: every, Timeout: timeout, Last: at, LastOK: at}
	}
	return Round{Name: name, Every: every, Timeout: timeout, Last: at, LastOK: prev.LastOK, Failures: prev.Failures + 1}
}

func sortedRounds(byName map[string]Round) []Round {
	return slices.Collect(func(yield func(Round) bool) {
		for _, name := range slices.Sorted(maps.Keys(byName)) {
			if !yield(byName[name]) {
				return
			}
		}
	})
}
