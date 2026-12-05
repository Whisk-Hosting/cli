package routes

import (
	"net/url"
	"strings"
)

func Ambiguous(escaped string) bool {
	decoded, err := url.PathUnescape(beforeQuery(escaped))
	if err != nil {
		return true
	}
	return dotSegment(decoded)
}

func beforeQuery(path string) string {
	if i := strings.IndexAny(path, "?#"); i != -1 {
		return path[:i]
	}
	return path
}

func dotSegment(p string) bool {
	for _, s := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if s == "." || s == ".." {
			return true
		}
	}
	return false
}
