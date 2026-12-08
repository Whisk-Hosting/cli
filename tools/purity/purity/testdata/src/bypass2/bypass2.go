package bypass2

import (
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"regexp"
	"slices"
	"thirdparty"
	"unsafe"
)

// C1: slices.SortedFunc and SortedStableFunc absorb map order, but ties keep arrival order.
func TieKeys(m map[string]int) []string { // want `PURE_MAP_ORDER`
	return slices.SortedStableFunc(maps.Keys(m), func(a, b string) int { return 0 })
}

// C2: maps.Collect absorbs map order, but when two pairs share a key the last one wins.
func Invert(m map[string]int) map[int]string { return maps.Collect(inverted(m)) } // want `PURE_MAP_ORDER`

func inverted(m map[string]int) iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for k, v := range m {
			if !yield(v, k) {
				return
			}
		}
	}
}

// C3: a package variable pointed at from a slice or a map made in a package variable.
var counter int64
var ptrs = []*int64{&counter}
var byName = map[string]*int64{"c": &counter}

func FromSlice() int64 { return *ptrs[0] } // want `PURE_GLOBAL_READ`

func FromMap() int64 { return *byName["c"] } // want `PURE_GLOBAL_READ`

// C4: a package variable reached through uintptr.
func Laundered() int64 { return *(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(&counter)))) } // want `PURE_(GLOBAL_READ|UNSAFE)`

// C5: json.Marshal calls MarshalJSON on fields, not only on the value it is given.
type wrapper struct{ E envJSON }

func MarshalField() string { // want `PURE_ENV`
	b, _ := json.Marshal(wrapper{})
	return string(b)
}

// C6: a String method in a dependency is trusted, and the linter does not check dependencies.
func DepString() string { return thirdparty.Version().String() } // want `PURE_CLOCK`

// C7: regexp.MatchReader reads runes from what it is given.
func MatchStdin() bool { // want `PURE_IO`
	ok, _ := regexp.MatchReader("^x", stdinRunes{})
	return ok
}

// C8: %p prints the address of a slice, a map or a struct pointer.
func AddrSlice() string { return fmt.Sprintf("%p", make([]int, 1)) } // want `PURE_RANDOM`

func AddrStruct() string { return fmt.Sprintf("%p", &struct{ n int }{}) } // want `PURE_RANDOM`

// C9: a large allocation's address, through uintptr.
func Big() uintptr { return uintptr(unsafe.Pointer(new([1 << 20]byte))) } // want `PURE_(RANDOM|UNSAFE)`
