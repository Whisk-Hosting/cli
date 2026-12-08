package bypass4

import (
	"cmp"
	"deep"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"time"
)

// E1: pointers inside what is printed print as addresses.
type node struct{ n int }

func AddrInSlice() string { return fmt.Sprint([]*node{{n: 1}}) } // want `PURE_RANDOM`

func AddrInField() string { return fmt.Sprint(struct{ P *node }{&node{n: 1}}) } // want `PURE_RANDOM`

// E2: a generic sort instantiated with floats at the call site: NaN keys keep the map's order.
func sortedKeys[K cmp.Ordered](m map[K]int) []K { return slices.Sorted(maps.Keys(m)) } // want `PURE_MAP_ORDER`

func FirstNaN(m map[float64]int) uint64 { return math.Float64bits(sortedKeys(m)[0]) } // want `PURE_MAP_ORDER`

// E3: a package variable made from the environment through a map literal.
var home = map[string]string{"v": os.Getenv("PURITY_ADV")}

func Home() string { return home["v"] } // want `PURE_ENV`

// E4: a String method in another package that calls the function it holds.
func Shown() string { return deep.Show(time.Now).String() } // want `PURE_CLOCK`
