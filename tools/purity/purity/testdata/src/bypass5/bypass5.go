package bypass5

import (
	"fmt"
	"store"
	"thirdparty"
)

// F1: a shell in another package changes an exported package variable with sync/atomic. The write
// is refused in every checked file, shells included, so in a program that passes no package
// changes another's variables, and reading one stays pure.
func Hits() int64 { return store.Count() }

// F2: fmt calls String on values nested in what it prints, and a dependency's String is not
// checked.
func PrintAnySlice() string { return fmt.Sprint([]any{thirdparty.Version()}) } // want `PURE_CLOCK`

func PrintDepField() string { return fmt.Sprint(struct{ S fmt.Stringer }{thirdparty.Version()}) } // want `PURE_CLOCK`
