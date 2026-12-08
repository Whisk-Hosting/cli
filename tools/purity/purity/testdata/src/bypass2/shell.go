//purity:shell

package bypass2

import (
	"encoding/json"
	"os"
	"sync/atomic"
)

type envJSON struct{}

func (envJSON) MarshalJSON() ([]byte, error) { return json.Marshal(os.Getenv("PURITY_ADV")) }

type stdinRunes struct{}

func (stdinRunes) ReadRune() (rune, int, error) {
	var b [1]byte
	_, err := os.Stdin.Read(b[:])
	return rune(b[0]), 1, err
}

func Hit() { atomic.AddInt64(&counter, 1) } // want `PURE_MUTATION`
