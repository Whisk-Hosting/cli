//purity:shell
package main

import (
	"fmt"
	"os"

	"github.com/whisk-run/contract/uismell"
)

func main() {
	b, err := os.ReadFile("/dev/stdin")
	if err != nil {
		fmt.Println(err)
		os.Exit(2)
	}
	r := uismell.Reported(uismell.Diff(string(b)))
	fmt.Print(r.Text)
	os.Exit(r.Code)
}
