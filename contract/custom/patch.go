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
	p, ok := strings.CutPrefix(unquoted(s), "b/")
	if !ok {
		return ""
	}
	return p
}

func unquoted(s string) string {
	if !strings.HasPrefix(s, `"`) {
		return s
	}
	if unq, err := strconv.Unquote(s); err == nil {
		return unq
	}
	return s
}

func hunkStart(header string) int {
	_, after, ok := strings.Cut(header, " +")
	if !ok {
		return 0
	}
	first, _, _ := strings.Cut(after, ",")
	digits, _, _ := strings.Cut(first, " ")
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0
	}
	return max(n, 1)
}
