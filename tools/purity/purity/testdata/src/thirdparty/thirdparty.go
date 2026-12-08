// Package thirdparty stands for a dependency: the linter reads it for facts but does not check it.
package thirdparty

import (
	"fmt"
	"io"
	"time"
)

type clock struct{}

func (clock) String() string { return time.Now().Format(time.RFC3339Nano) }

// Version answers a fmt.Stringer, as a library's version or build info might.
func Version() fmt.Stringer { return clock{} }

type scrambler struct{}

func (scrambler) Write(p []byte) (int, error) {
	for i := range p {
		p[i] = 'z'
	}
	return len(p), nil
}

// Sink answers a writer, as a library's log sink might.
func Sink() io.Writer { return scrambler{} }
