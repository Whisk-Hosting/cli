package purity_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/whiskcloud/cli/tools/purity/purity"
	"golang.org/x/tools/go/analysis/analysistest"
)

// slow: it analyses the standard library from source for the facts the test cases need
func TestBypasses(t *testing.T) {
	analysistest.Run(findingsOnly{t, map[string]bool{}}, analysistest.TestData(), purity.Analyzer, "bypass", "bypass2", "bypass3", "bypass4", "bypass5", "store", "bypass6", "bypass7", "bypass8")
}

type findingsOnly struct {
	t    *testing.T
	seen map[string]bool
}

func (f findingsOnly) Errorf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if strings.Contains(msg, "unexpected fact") || f.seen[msg] {
		return
	}
	f.seen[msg] = true
	f.t.Helper()
	f.t.Error(msg)
}
