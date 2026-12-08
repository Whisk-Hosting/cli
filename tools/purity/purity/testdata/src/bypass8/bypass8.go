// Package bypass8 changes package variables through interface calls the linter trusts or whose
// arguments it does not count as changed.
package bypass8

var buf = []byte("abcd")

var mine int64

func First() byte { return buf[0] } // want `PURE_GLOBAL_READ`

func Mine() int64 { return mine } // want `PURE_GLOBAL_READ`
