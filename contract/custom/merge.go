//whisk:pure

package custom

import "slices"

func Meets(c Change, released []string) []string {
	var out []string
	for _, p := range released {
		if names(c, p) {
			out = append(out, p)
		}
	}
	return out
}

func Naming(changes []Change, p string) []Change {
	return slices.DeleteFunc(slices.Clone(changes), func(c Change) bool { return !names(c, p) })
}
