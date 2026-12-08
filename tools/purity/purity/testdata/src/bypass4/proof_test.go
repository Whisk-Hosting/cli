package bypass4

// Run the proofs from tools/purity/purity: GOPATH=$PWD/testdata GO111MODULE=off go test -v bypass4

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"strings"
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

func TestAddresses(t *testing.T) {
	many(t, "E1 AddrInSlice", AddrInSlice)
	many(t, "E1 AddrInField", AddrInField)
}

func TestNaNOrder(t *testing.T) {
	m := map[float64]int{}
	for i := range 8 {
		m[math.Float64frombits(0x7ff8000000000001+uint64(i))] = i
	}
	many(t, "E2 FirstNaN", func() string { return fmt.Sprintf("%x", FirstNaN(m)) })
}

func TestHome(t *testing.T) {
	if os.Getenv("PROBE") != "" {
		fmt.Println(Home())
		return
	}
	run := func(v string) string {
		cmd := exec.Command(os.Args[0], "-test.run=^TestHome$")
		cmd.Env = append(os.Environ(), "PROBE=1", "PURITY_ADV="+v)
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.SplitN(string(out), "\n", 2)[0]
	}
	differs(t, "E3 Home", run("x"), run("y"))
}

func TestShown(t *testing.T) {
	a := Shown()
	time.Sleep(time.Millisecond)
	differs(t, "E4 Shown", a, Shown())
}
