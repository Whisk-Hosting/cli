package p

import (
	"context"
	"dep"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func Add(a, b int) int { return a + b } // want Add:"pure"

func Shout(s string) string { return strings.ToUpper(dep.Upper(s)) } // want Shout:"pure"

func Late(deadline int64) bool { // want Late:"reads the clock" `PURE_CLOCK: Late is not pure: it reads the clock \(dep.Now → time.Now\)\. Fix: take the time as a parameter, or move it into a file that starts //purity:shell\.`
	if dep.Now() > deadline {
		return true
	}
	return false
}

func Bump(xs []int) { // want Bump:"changes 1"
	xs[0] = 1 // want `PURE_MUTATION: writes into xs\[…\]`
}

func Grow(xs []int) []int { // want Grow:"changes 1"
	return append(xs, 1) // want "PURE_MUTATION: append can write into the spare room of xs"
}

func Built() []int { return append([]int{}, 1) } // want Built:"pure"

func Total(n int) int { // want Total:"pure"
	total := 0
	for i := range n {
		total += i // want "PURE_MUTATION: reassigns total"
	}
	return total
}

func Sorted(xs []int) []int { return slices.Sorted(slices.Values(xs)) } // want Sorted:"pure"

func Keys(m map[string]int) []string { return slices.Sorted(maps.Keys(m)) } // want Keys:"pure"

func SortIn(xs []int) { // want SortIn:"changes 1"
	slices.Sort(xs) // want "PURE_MUTATION: slices.Sort changes xs"
}

func SortVia(xs []int) { // want SortVia:"changes 1"
	dep.SortIn(xs) // want "PURE_MUTATION: dep.SortIn changes xs"
}

type T struct{ A int }

func Decode(b []byte) (T, error) { // want Decode:"pure"
	var t T
	err := json.Unmarshal(b, &t)
	return t, err
}

func FirstKey(m map[string]int) string { // want FirstKey:"iteration order" "PURE_MAP_ORDER: FirstKey is not pure"
	for k := range m {
		return k
	}
	return ""
}

var counter int // want counter:"mutable=true"

func Inc() int { // want Inc:"changes a package variable" "PURE_GLOBAL_READ: Inc is not pure"
	counter++ // want "PURE_MUTATION: \\+\\+ changes counter"
	return 0
}

func Many() bool { // want Many:"reads a package variable" "PURE_GLOBAL_READ: Many is not pure"
	if counter > 2 {
		return true
	}
	return false
}

var home = os.Getenv("HOME") // want home:"taint=reads the machine's environment"

func Home() string { return home } // want Home:"reads the machine's environment" "PURE_ENV: Home is not pure"

func Twice(f func(int) int, x int) int { return f(f(x)) } // want Twice:"calls 1"

func UseTwice() int { return Twice(func(x int) int { return x + 1 }, 2) } // want UseTwice:"pure"

func clock(x int) int { return x + int(dep.Now()) } // want clock:"reads the clock" "PURE_CLOCK: clock is not pure"

func Decide(x int) bool { // want Decide:"reads the clock" "PURE_CLOCK: Decide is not pure"
	if Twice(clock, x) > 3 {
		return true
	}
	return false
}

type Box struct{ n int }

func (b *Box) Set(n int) { // want Set:"changes 1"
	b.n = n // want `PURE_MUTATION: writes into b.n`
}

type Bag struct{ items []int }

func (b Bag) First() { // want First:"changes 1"
	b.items[0] = 2 // want `PURE_MUTATION: writes into b.items\[…\]`
}

func SortedKeys(m map[string]int) []string { // want SortedKeys:"pure"
	keys := []string{}
	for k := range m {
		keys = append(keys, k) // want "PURE_MUTATION: reassigns keys" "PURE_MUTATION: append can write"
	}
	slices.Sort(keys) // want "PURE_MUTATION: slices.Sort changes keys"
	return keys
}

func Sum(m map[string]int) int { // want Sum:"pure"
	total := 0
	for _, v := range m {
		total += v // want "PURE_MUTATION: reassigns total"
	}
	return total
}

func AnyBad(m map[string]int) bool { // want AnyBad:"pure"
	for _, v := range m {
		if v < 0 {
			return false
		}
	}
	return true
}

func Render(n int) string { // want Render:"pure"
	var b strings.Builder
	fmt.Fprintf(&b, "%d", n)
	return b.String()
}

func RenderTwice(n int) string { // want RenderTwice:"pure"
	var b strings.Builder
	fmt.Fprintf(&b, "%d", n) // want "PURE_MUTATION: fmt.Fprintf changes &b through its methods"
	fmt.Fprintf(&b, "%d", n) // want "PURE_MUTATION: fmt.Fprintf changes &b through its methods"
	return b.String()
}

func KeysInOrder(m map[string]int) []string { // want `PURE_MAP_ORDER` KeysInOrder:"depends on a map.s iteration order"
	keys := []string{}
	for k := range m {
		keys = append(keys, k) // want "PURE_MUTATION: reassigns keys" "PURE_MUTATION: append can write"
	}
	return keys
}

func Cancelled(err error) bool { return errors.Is(err, context.Canceled) } // want Cancelled:"calls 1"

type Counter struct{ n int }

func (c *Counter) Bump() { c.n++ } // want Bump:"changes 1" `PURE_MUTATION`

func (c *Counter) String() string { return strconv.Itoa(c.n) } // want String:"pure"

func Show(c *Counter) string { return fmt.Sprint(c) } // want Show:"calls 1"

func Month(s string) (time.Time, error) { return time.Parse("2006-01", s) } // want Month:"pure"

func Zoned(s string) (time.Time, error) { return time.Parse(time.RFC1123, s) } // want Zoned:"reads the machine's environment" `PURE_ENV`

func Copied(m map[string]int) map[string]int { return maps.Clone(m) } // want Copied:"pure"

func Kind(x any) string { // want Kind:"pure"
	switch v := x.(type) {
	case int:
		return strconv.Itoa(v)
	}
	return ""
}
