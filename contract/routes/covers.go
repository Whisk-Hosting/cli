package routes

import "strings"

func CoversAll(patterns []string) bool {
	var open []string
	deepest := 0
	for _, p := range patterns {
		segs := segments(p)
		if !allWildcards(segs) {
			continue
		}
		open = append(open, p)
		deepest = max(deepest, len(segs))
	}
	if len(open) == 0 {
		return false
	}
	for depth := 0; depth <= deepest+1; depth++ {
		if !MatchAny(open, "/"+strings.Repeat("x/", depth)) {
			return false
		}
	}
	return true
}

func allWildcards(segs []string) bool {
	for _, s := range segs {
		if strings.Trim(s, "*") != "" {
			return false
		}
	}
	return true
}
