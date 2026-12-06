package supply

import (
	"embed"
	"maps"
	"slices"
	"strings"
)

const VouchedDir = "contract/supply/vouched"

//go:embed vouched
var vouchedFiles embed.FS

func Vouched() map[string]string {
	return maps.Collect(vouchedEntries())
}

func vouchedEntries() func(yield func(string, string) bool) {
	entries, _ := vouchedFiles.ReadDir("vouched")
	names := slices.Sorted(slices.Values(namesOf(entries)))
	return func(yield func(string, string) bool) {
		for _, n := range names {
			b, _ := vouchedFiles.ReadFile("vouched/" + n)
			for line := range strings.Lines(string(b)) {
				if key, why, ok := allowLine(line); ok && !yield(key, why) {
					return
				}
			}
		}
	}
}

func namesOf[E interface{ Name() string }](entries []E) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, e := range entries {
			if !yield(e.Name()) {
				return
			}
		}
	})
}
