//whisk:pure

package custom

import (
	"fmt"
	"regexp"
	"strconv"
)

const LineCommitter = "Whisk"

func LineSubject(product string, number int) string {
	return fmt.Sprintf("%s release %d", product, number)
}

var lineSubject = regexp.MustCompile(`^(\S.*) release ([1-9][0-9]{0,8})$`)

func LineRelease(subject string) (product string, number int, ok bool) {
	m := lineSubject.FindStringSubmatch(subject)
	if m == nil {
		return "", 0, false
	}
	n, err := strconv.Atoi(m[2])
	return m[1], n, err == nil
}

func IsLineSubject(subject string) bool {
	_, _, ok := LineRelease(subject)
	return ok
}
