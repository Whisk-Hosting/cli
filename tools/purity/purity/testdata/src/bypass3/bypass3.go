package bypass3

import (
	"deep"
	"encoding/json"
	"net/url"
	"os"
	"time"
)

// D1: a package variable changed through a pointer a call answers is not seen as changing.
var counter int64

func Counter() int64 { return counter } // want `PURE_GLOBAL_READ`

// D2: a function held four structs deep, by a constructor in another package.
func NestedElsewhere() int64 { return deep.New(time.Now).Run().UnixNano() } // want `PURE_CLOCK`

// D3: net/url is cleared, but it reads GODEBUG.
func HostOf(raw string) string { // want `PURE_ENV`
	u, err := url.Parse(raw)
	if err != nil {
		return "error"
	}
	return u.Host
}

// D4: a time decoded from text takes the machine's zone when its offset matches the machine's.
func ZoneOfJSON(s string) string { // want `PURE_ENV`
	var v struct{ T time.Time }
	_ = json.Unmarshal([]byte(`{"T":"`+s+`"}`), &v)
	n, _ := v.T.Zone()
	return n
}

// D5: a package variable made from os.Args.
var prog = os.Args[0]

func Prog() string { return prog } // want `PURE_ENV`
