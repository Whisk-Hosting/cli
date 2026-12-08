// Package deep builds nested holders in a package of its own.
package deep

import (
	"fmt"
	"time"
)

type D struct{ f func() time.Time }
type C struct{ d *D }
type B struct{ c *C }
type A struct{ b *B }

func New(f func() time.Time) *A { return &A{b: &B{c: &C{d: &D{f: f}}}} }

func (a *A) Run() time.Time { return a.b.c.d.f() }

// Clock prints what the function it holds answers.
type Clock struct{ f func() time.Time }

func (c *Clock) String() string { return c.f().Format(time.RFC3339Nano) }

// Show answers a fmt.Stringer for f.
func Show(f func() time.Time) fmt.Stringer { return &Clock{f: f} }
