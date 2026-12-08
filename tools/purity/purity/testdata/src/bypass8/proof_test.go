package bypass8

// Run the proofs from tools/purity/purity: GOPATH=$PWD/testdata GO111MODULE=off go test -v bypass8

import "testing"

func TestWrites(t *testing.T) {
	a, b := First(), Mine()
	Scramble()
	Load()
	if a == First() || b == Mine() {
		t.Fatalf("not proven: %d %d → %d %d", a, b, First(), Mine())
	}
	t.Logf("I1 First: %d ≠ %d", a, First())
	t.Logf("I2 Mine: %d ≠ %d", b, Mine())
}
