//whisk:pure

package custom

import (
	"strconv"
	"strings"
)

func PatchAdded(patch string) map[string][]Line {
	out := map[string][]Line{}
	file, next := "", 0
	for _, l := range strings.Split(patch, "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "):
			file, next = "", 0
		case next == 0 && strings.HasPrefix(l, "+++ "):
			file = patchPath(strings.TrimPrefix(l, "+++ "))
		case strings.HasPrefix(l, "@@ "):
			next = hunkStart(l)
		case next > 0 && strings.HasPrefix(l, "+"):
			if file != "" {
				out[file] = append(out[file], Line{Number: next, Text: l[1:]})
			}
			next++
		case next > 0 && strings.HasPrefix(l, " "):
			next++
		}
	}
	return out
}

func patchPath(s string) string {
	if strings.HasPrefix(s, `"`) {
		if unq, err := strconv.Unquote(s); err == nil {
			s = unq
		}
	}
	p, ok := strings.CutPrefix(s, "b/")
	if !ok {
		return ""
	}
	return p
}

func hunkStart(header string) int {
	_, after, ok := strings.Cut(header, " +")
	if !ok {
		return 0
	}
	digits, _, _ := strings.Cut(after, ",")
	digits, _, _ = strings.Cut(digits, " ")
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0
	}
	return max(n, 1)
}
