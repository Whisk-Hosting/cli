// Package bypass7 changes package variables by handing them to an interface method that writes
// what it is given. Nothing reports the writes, and the readers pass as pure.
package bypass7

var buf [4]byte

var log = make([]byte, 4)

func First() byte { return buf[0] } // want `PURE_GLOBAL_READ`

func LogFirst() byte { return log[0] } // want `PURE_GLOBAL_READ`
