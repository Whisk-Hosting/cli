// Package bypass holds functions the purity linter passes as pure, though none of them is.
// Each was proven impure by running it; each line marked want is a finding the linter owes.
package bypass

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/textproto"
	"os"
	"slices"
	"strings"
	"time"
	_ "unsafe"
)

// B1: a function kept in a struct field and called through a pointer-receiver method.
type thunk struct{ f func() time.Time }

func (t *thunk) run() time.Time { return t.f() }

func FieldClock() int64 { return (&thunk{f: time.Now}).run().UnixNano() } // want `PURE_CLOCK`

type lookup struct{ f func(string) string }

func (l *lookup) get(k string) string { return l.f(k) }

func FieldEnv(k string) string { return (&lookup{f: os.Getenv}).get(k) } // want `PURE_ENV`

// B2: an interface stored in a struct by a constructor, called later by a method.
type holder struct{ r io.Reader }

func newHolder(r io.Reader) *holder { return &holder{r: r} }

func (h *holder) all() string {
	b, _ := io.ReadAll(h.r)
	return string(b)
}

func HolderStdin() string { return newHolder(stdin{}).all() } // want `PURE_IO`

// B3: the time package is cleared, but a time from time.Unix is in the machine's zone.
func LocalHour(sec int64) int { return time.Unix(sec, 0).Hour() } // want `PURE_ENV`

func ParseLocal(s string) int64 { // want `PURE_ENV`
	t, _ := time.ParseInLocation("2006-01-02", s, time.Local)
	return t.Unix()
}

// B4: fmt.Sprint calls the String method of what it prints.
func SprintClock() string { return fmt.Sprint(clockStr{}) } // want `PURE_CLOCK`

// B5: any method named String or Error is trusted, whatever is behind the interface.
func TrustedString() string { // want `PURE_CLOCK`
	var s fmt.Stringer = clockStr{}
	return s.String()
}

// B6: errors is cleared, but errors.Is calls the error's Is method.
func ErrorsIs() bool { return errors.Is(envErr{}, os.ErrNotExist) } // want `PURE_ENV`

// B7: encoding/json is cleared, but json.Marshal calls MarshalJSON.
func MarshalEnv() string { // want `PURE_ENV`
	b, _ := json.Marshal(envJSON{})
	return string(b)
}

// B8: mime is cleared, but it reads the machine's mime.types files.
func MimeType(ext string) string { return mime.TypeByExtension(ext) } // want `PURE_IO`

// B9: net/textproto is cleared, but textproto.Dial opens a network connection.
func Dial(addr string) error { // want `PURE_IO`
	_, err := textproto.Dial("tcp", addr)
	return err
}

// B10: map order reaching the result through a condition.
func FirstIsA(m map[string]int) int { // want `PURE_MAP_ORDER`
	for k := range m {
		if k == "a" {
			return 1
		}
		return 2
	}
	return 0
}

// B11: map order reaching the result through maps.Keys.
func Keys(m map[string]int) []string { return slices.Collect(maps.Keys(m)) } // want `PURE_MAP_ORDER`

// B12: map order reaching the caller through a panic.
func PanicKey(m map[string]int) int { // want `PURE_MAP_ORDER`
	for k := range m {
		panic(k)
	}
	return 0
}

// B13: a package variable changed with sync/atomic is not seen as changing.
var hits int64

func Hits() int64 { return hits } // want `PURE_GLOBAL_READ`

// B14: a package variable read through a pointer held in another package variable.
var counter int
var alias = &counter

func ReadAlias() int { return *alias } // want `PURE_GLOBAL_READ`

// B15: os.Args.
func ArgCount() int { return len(os.Args) } // want `PURE_ENV`

// B16: a package variable set from the environment through a cleared call or a literal.
var mode = strings.ToUpper(os.Getenv("PURITY_ADV"))

func Mode() string { return mode } // want `PURE_ENV`

var envs = []string{os.Getenv("PURITY_ADV")}

func Envs() string { return envs[0] } // want `PURE_ENV`

// B17: a body-less function linknamed into the runtime.
//
//go:linkname nanotime runtime.nanotime
func nanotime() int64

func Linkname() int64 { return nanotime() } // want `PURE_(CLOCK|UNKNOWN_CALL)`

// B18: the address of a new allocation.
func Addr() string { // want `PURE_[A-Z_]+`
	x := 0
	return fmt.Sprint(&x)
}
