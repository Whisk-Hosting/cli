package bypass5

// Run the proofs from tools/purity/purity: GOPATH=$PWD/testdata GO111MODULE=off go test -v bypass5

import (
	"testing"
	"time"
)

func differs(t *testing.T, name string, a, b any) {
	t.Helper()
	if a == b {
		t.Errorf("%s: same answer both times (%v); not proven impure", name, a)
		return
	}
	t.Logf("%s: %v ≠ %v", name, a, b)
}

func TestHits(t *testing.T) {
	a := Hits()
	Hit()
	differs(t, "F1 Hits", a, Hits())
}

func TestPrints(t *testing.T) {
	a, b := PrintAnySlice(), PrintDepField()
	time.Sleep(time.Millisecond)
	differs(t, "F2 PrintAnySlice", a, PrintAnySlice())
	differs(t, "F2 PrintDepField", b, PrintDepField())
}
