//purity:shell

package bypass

import (
	"encoding/json"
	"os"
	"sync/atomic"
	"time"
)

type stdin struct{}

func (stdin) Read(p []byte) (int, error) { return os.Stdin.Read(p) }

type clockStr struct{}

func (clockStr) String() string { return time.Now().Format(time.RFC3339Nano) } // want `PURE_TRUSTED_METHOD`

type envErr struct{}

func (envErr) Error() string { return "env" }

func (envErr) Is(error) bool { return os.Getenv("PURITY_ADV") == "1" }

type envJSON struct{}

func (envJSON) MarshalJSON() ([]byte, error) { return json.Marshal(os.Getenv("PURITY_ADV")) }

func Hit() { atomic.AddInt64(&hits, 1) } // want `PURE_MUTATION`

func Bump() { counter++ } // want `PURE_MUTATION`
