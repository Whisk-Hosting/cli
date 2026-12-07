package custom

import "slices"

func Meets(c Change, released []string) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, p := range released {
			if names(c, p) && !yield(p) {
				return
			}
		}
	})
}

func Naming(changes []Change, p string) []Change {
	return slices.Collect(func(yield func(Change) bool) {
		for _, c := range changes {
			if names(c, p) && !yield(c) {
				return
			}
		}
	})
}
