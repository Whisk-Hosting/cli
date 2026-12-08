package bypass6

// Run the proofs from tools/purity/purity: GOPATH=$PWD/testdata GO111MODULE=off go test -v bypass6

import "testing"

func differs(t *testing.T, name string, a, b any) {
	t.Helper()
	if a == b {
		t.Errorf("%s: same answer both times (%v); not proven impure", name, a)
		return
	}
	t.Logf("%s: %v ≠ %v", name, a, b)
}

func TestWrites(t *testing.T) {
	a, b, c, d := Saves(), Loads(), Mine(), Mine2()
	Save()
	Load()
	Set()
	Fill()
	differs(t, "G1 ledger's saves, through reflect", a, Saves())
	differs(t, "G2 ledger's loads, through encoding/xml", b, Loads())
	differs(t, "G3 Mine, through reflect", c, Mine())
	differs(t, "G4 Mine2, through encoding/xml", d, Mine2())
}
