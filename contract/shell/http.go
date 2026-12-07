package shell

import (
	"net/http"
	"time"

	"github.com/whisk-run/contract/run/runhttp"
)

type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

func SystemDoer(timeout time.Duration) Doer { return runhttp.Client(timeout) }
