package bypass3

// Run the proofs from tools/purity/purity with the Go the linter is built with (1.26; D3 needs a
// Go that knows urlstrictcolons): GOPATH=$PWD/testdata GO111MODULE=off go test -v bypass3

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
	if probe == "Prog" {
		cmd.Args[0] = env[0]
	}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v %s", probe, err, out)
	}
	s := string(out)
	return s[:strings.Index(s, "\n")]
}

func TestProbe(t *testing.T) {
	switch os.Getenv("PROBE") {
	case "":
		t.Skip("run by other tests")
	case "HostOf":
		fmt.Println(HostOf("http://a:1:2/"))
	case "ZoneOfJSON":
		fmt.Printf("%q\n", ZoneOfJSON("2026-01-01T00:00:00+13:00"))
	case "Prog":
		fmt.Println(Prog())
	}
}

func differs(t *testing.T, name string, a, b any) {
	t.Helper()
	if a == b {
		t.Errorf("%s: same answer both times (%v); not proven impure", name, a)
		return
	}
	t.Logf("%s: %v ≠ %v", name, a, b)
}

func TestCounter(t *testing.T) {
	a := Counter()
	Hit()
	differs(t, "D1 Counter", a, Counter())
}

func TestNestedElsewhere(t *testing.T) {
	a := NestedElsewhere()
	time.Sleep(time.Millisecond)
	differs(t, "D2 NestedElsewhere", a, NestedElsewhere())
}

func TestTheMachineDecides(t *testing.T) {
	differs(t, "D3 HostOf", child(t, "HostOf"), child(t, "HostOf", "GODEBUG=urlstrictcolons=1"))
	differs(t, "D4 ZoneOfJSON", child(t, "ZoneOfJSON", "TZ=UTC"), child(t, "ZoneOfJSON", "TZ=Pacific/Auckland"))
	differs(t, "D5 Prog", child(t, "Prog", "first-name"), child(t, "Prog", "second-name"))
}
