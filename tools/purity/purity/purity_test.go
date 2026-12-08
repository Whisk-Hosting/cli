package purity_test

import (
	"testing"

	"github.com/whiskcloud/cli/tools/purity/purity"
	"golang.org/x/tools/go/analysis/analysistest"
)

// slow: it analyses the standard library from source for the facts the test cases need
func TestPurity(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), purity.Analyzer, "dep", "p")
}
