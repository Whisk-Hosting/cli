package whisk

import (
	"testing"
	"time"

	"github.com/whisk-run/cli/internal/api"
)

func TestPhaseLine(t *testing.T) {
	at := time.Date(2026, 12, 8, 9, 30, 5, 0, time.UTC)
	cases := []struct {
		name  string
		phase api.Phase
		line  string
		shown bool
	}{
		{"the wait in the queue is no step", api.Phase{Phase: "queued"}, "", false},
		{"a step", api.Phase{Phase: "building"}, "  09:30:05  building", true},
		{"a step with what it ran", api.Phase{Phase: "migrating", Detail: "node migrate.js"}, "  09:30:05  migrating  node migrate.js", true},
	}
	for _, c := range cases {
		line, shown := phaseLine(c.phase, at)
		if line != c.line || shown != c.shown {
			t.Errorf("%s: got %q %v, want %q %v", c.name, line, shown, c.line, c.shown)
		}
	}
}
