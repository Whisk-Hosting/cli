package manifest

import (
	"slices"
	"strings"
)

const roundMinute = 5

func RoundCron(expr string) bool {
	sets, ok := parseCronSets(withoutZone(strings.TrimSpace(expr)))
	if !ok {
		return false
	}
	minutes := slices.Collect(func(yield func(int) bool) {
		for m := range 60 {
			if sets.minute[m] && !yield(m) {
				return
			}
		}
	})
	return len(minutes) > 0 && len(minutes) <= 60/roundMinute && !slices.ContainsFunc(minutes, func(m int) bool { return m%roundMinute != 0 })
}

func withoutZone(expr string) string {
	first, after, ok := strings.Cut(expr, " ")
	if ok && (strings.HasPrefix(first, "TZ=") || strings.HasPrefix(first, "CRON_TZ=")) {
		return strings.TrimSpace(after)
	}
	return expr
}
