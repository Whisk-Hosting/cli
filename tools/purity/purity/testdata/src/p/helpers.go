//purity:shell

package p // want "PURE_SHELL_PURE: helpers.go says it is a shell"

func Half(n int) int { return n / 2 } // want Half:"pure"
