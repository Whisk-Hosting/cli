package bypass2

// Run the proofs from tools/purity/purity: GOPATH=$PWD/testdata GO111MODULE=off go test -v bypass2

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func child(t *testing.T, probe string, env ...string) string {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestProbe$")
	cmd.Env = append(os.Environ(), append(env, "PROBE="+probe)...)
	cmd.Stdin = strings.NewReader(strings.Join(env, ","))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v %s", probe, err, out)
	}
	s := string(out)
	return s[:strings.Index(s, "\n")]
}

func TestProbe(t *testing.T) {
	var out any
	switch os.Getenv("PROBE") {
	case "":
		t.Skip("run by other tests")
	case "MarshalField":
		out = MarshalField()
	case "MatchStdin":
		out = MatchStdin()
	}
	fmt.Println(out)
}

func differs(t *testing.T, name string, a, b any) {
	t.Helper()
	if a == b {
		t.Errorf("%s: same answer both times (%v); not proven impure", name, a)
		return
	}
	t.Logf("%s: %v ≠ %v", name, a, b)
}

func many(t *testing.T, name string, f func() string) {
	t.Helper()
	seen := map[string]bool{}
	for range 200 {
		seen[f()] = true
	}
	if len(seen) < 2 {
		t.Errorf("%s: one answer in 200 calls; not proven impure", name)
		return
	}
	t.Logf("%s: %d different answers in 200 calls with the same arguments", name, len(seen))
}

func TestMapOrder(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5, "f": 6, "g": 7, "h": 8}
	many(t, "C1 TieKeys", func() string { return strings.Join(TieKeys(m), ",") })
	dup := map[string]int{"a": 1, "b": 1, "c": 1, "d": 1}
	many(t, "C2 Invert", func() string { return Invert(dup)[1] })
}

func TestPackageVariables(t *testing.T) {
	a, b, c := FromSlice(), FromMap(), Laundered()
	Hit()
	differs(t, "C3 FromSlice", a, FromSlice())
	differs(t, "C3 FromMap", b, FromMap())
	differs(t, "C4 Laundered", c, Laundered())
}

func TestTheMachineDecides(t *testing.T) {
	differs(t, "C5 MarshalField", child(t, "MarshalField", "PURITY_ADV=x"), child(t, "MarshalField", "PURITY_ADV=y"))
	differs(t, "C7 MatchStdin", child(t, "MatchStdin", "x=1"), child(t, "MatchStdin", "y=1"))
}

func TestClockAndAddresses(t *testing.T) {
	a := DepString()
	time.Sleep(time.Millisecond)
	differs(t, "C6 DepString", a, DepString())
	many(t, "C8 AddrSlice", AddrSlice)
	many(t, "C8 AddrStruct", AddrStruct)
	many(t, "C9 Big", func() string { return fmt.Sprint(Big()) })
}
