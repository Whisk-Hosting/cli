package routes

import "strings"

func Match(pattern, path string) bool {
	return matchSegments(segments(pattern), segments(path))
}

func MatchAny(patterns []string, path string) bool {
	for _, p := range patterns {
		if Match(p, path) {
			return true
		}
	}
	return false
}

func segments(p string) []string {
	p = strings.TrimSuffix(p, "/")
	if p == "" {
		return []string{}
	}
	return strings.Split(strings.TrimPrefix(p, "/"), "/")
}

func matchSegments(pat, path []string) bool {
	rest := make([]bool, len(path)+1)
	rest[len(path)] = true
	for i := len(pat) - 1; i >= 0; i-- {
		cur := make([]bool, len(path)+1)
		for j := len(path); j >= 0; j-- {
			switch {
			case pat[i] == "**":
				cur[j] = rest[j] || (j < len(path) && cur[j+1])
			case j < len(path):
				cur[j] = rest[j+1] && matchSegment(pat[i], path[j])
			}
		}
		rest = cur
	}
	return rest[0]
}

func matchSegment(pat, s string) bool {
	if !strings.Contains(pat, "*") {
		return pat == s
	}
	parts := strings.Split(pat, "*")
	if !strings.HasPrefix(s, parts[0]) {
		return false
	}
	s = s[len(parts[0]):]
	for i := 1; i < len(parts)-1; i++ {
		idx := strings.Index(s, parts[i])
		if idx < 0 {
			return false
		}
		s = s[idx+len(parts[i]):]
	}
	return strings.HasSuffix(s, parts[len(parts)-1])
}
