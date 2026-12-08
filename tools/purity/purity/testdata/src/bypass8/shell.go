//purity:shell

package bypass8

import (
	"encoding/json"
	"strings"
	"thirdparty"
)

// I1: Write is trusted not to change its bytes, but a dependency's Write is not checked.
func Scramble() { _, _ = thirdparty.Sink().Write(buf) } // want `PURE_MUTATION`

// I2: an interface argument is not counted as changed, though a pointer inside it is written.
type decoder interface{ Decode(v any) error }

func load(d decoder) { _ = d.Decode(&mine) } // want `PURE_MUTATION`

func Load() { load(json.NewDecoder(strings.NewReader("5"))) } // want `PURE_MUTATION`
