package p

import (
	"io"
	"time"
)

type Scribbler struct{ src io.Reader }

func (s Scribbler) Write(b []byte) (int, error) { return s.src.Read(b) } // want `PURE_TRUSTED_METHOD` `PURE_MUTATION` Write:"changes 10; calls 1"

type Copier struct{ dst io.Writer }

func (c Copier) Write(b []byte) (int, error) { return c.dst.Write(b) } // want Write:"calls 1"

type Clocked interface{ At(t time.Time) int }

func StampWith(c Clocked, t time.Time) int { return c.At(t) } // want StampWith:"calls 1"
