package dep

import (
	"slices"
	"time"
)

func Now() int64 { return time.Now().Unix() } // want Now:`reads the clock` "PURE_CLOCK: Now is not pure"

func Upper(s string) string { return s + "!" } // want Upper:"pure"

func SortIn(xs []int) { slices.Sort(xs) } // want SortIn:"changes 1" "PURE_MUTATION: slices.Sort changes xs"
