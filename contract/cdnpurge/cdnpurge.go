package cdnpurge

import "strings"

const MaxPaths = 20

func PathProblem(p string) string {
	switch {
	case !strings.HasPrefix(p, "/"):
		return "does not start with /"
	case strings.ContainsAny(p, " \t\r\n#?"):
		return "holds a space, # or ?"
	case strings.Contains(strings.TrimSuffix(p, "*"), "*"):
		return "has a * before its end"
	case len(p) > 1024:
		return "is longer than 1024 characters"
	}
	return ""
}
