//purity:shell

package bypass5

import (
	"store"
	"sync/atomic"
)

func Hit() { atomic.AddInt64(&store.Hits, 1) } // want `PURE_MUTATION|PURE_GLOBAL_WRITE`
