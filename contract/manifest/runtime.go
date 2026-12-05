package manifest

import (
	"maps"
	"slices"
)

const File = "whisk.yaml"

func SameBuild(a, b Manifest) bool {
	return a.Build.Dockerfile == b.Build.Dockerfile &&
		slices.Equal(sortedSet(a.Build.Secrets), sortedSet(b.Build.Secrets)) &&
		maps.Equal(a.Env, b.Env) &&
		slices.Equal(sortedSet(staticDirs(a.Static)), sortedSet(staticDirs(b.Static))) &&
		a.B2B == b.B2B
}

func SettingsOnly(changed []string, before, after Manifest) bool {
	return !slices.ContainsFunc(changed, func(p string) bool { return p != File }) && SameBuild(before, after)
}

func staticDirs(s []Static) []string {
	out := make([]string, 0, len(s))
	for _, st := range s {
		out = append(out, st.Dir)
	}
	return out
}

func sortedSet(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return slices.Compact(out)
}
