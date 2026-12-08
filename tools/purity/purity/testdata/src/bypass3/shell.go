//purity:shell

package bypass3

import "sync/atomic"

func counterAt() *int64 { return &counter }

func Hit() { atomic.AddInt64(counterAt(), 1) } // want `PURE_MUTATION|PURE_GLOBAL_WRITE`
