package whisk

import (
	"net/http"
	"strings"

	"github.com/whisk-run/cli/internal/api"
)

func missingKey(r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return false
	}
	return !api.NoReplay(strings.TrimPrefix(r.URL.Path, "/v1")) && r.Header.Get("Idempotency-Key") == ""
}
