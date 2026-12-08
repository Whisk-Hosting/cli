package bypass7

// Run the proofs from tools/purity/purity: GOPATH=$PWD/testdata GO111MODULE=off go test -v bypass7

import "testing"

func TestWrites(t *testing.T) {
	a, b := First(), LogFirst()
	Fill("abcd")
	Read("wxyz")
	if a == First() || b == LogFirst() {
		t.Fatalf("not proven: %d %d → %d %d", a, b, First(), LogFirst())
	}
	t.Logf("H1 First: %d ≠ %d", a, First())
	t.Logf("H2 LogFirst: %d ≠ %d", b, LogFirst())
}
