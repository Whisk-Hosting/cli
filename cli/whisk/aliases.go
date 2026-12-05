package whisk

import (
	"slices"

	"github.com/spf13/cobra"
)

var lookupNames = []string{"info", "show", "get"}

func aliasLookups(root *cobra.Command) {
	for _, c := range root.Commands() {
		subs := c.Commands()
		taken := func(name string) bool {
			return slices.ContainsFunc(subs, func(s *cobra.Command) bool { return s.Name() == name || s.HasAlias(name) })
		}
		for _, sub := range subs {
			if !slices.Contains(lookupNames, sub.Name()) {
				continue
			}
			for _, n := range lookupNames {
				if !taken(n) {
					sub.Aliases = append(sub.Aliases, n)
				}
			}
		}
		aliasLookups(c)
	}
}
