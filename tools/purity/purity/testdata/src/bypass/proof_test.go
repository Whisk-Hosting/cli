package bypass

// Run the proofs from tools/purity/purity: GOPATH=$PWD/testdata GO111MODULE=off go test -v bypass

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// child runs this test binary again with env added and the named probe, and answers what it printed.
func child(t *testing.T, probe string, args []string, env ...string) string {
	t.Helper()
	cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestProbe$"}, args...)...)
	cmd.Env = append(os.Environ(), append(env, "PROBE="+probe)...)
	cmd.Stdin = strings.NewReader("stdin-" + probe + strings.Join(env, ","))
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
	case "LocalHour":
		out = LocalHour(0)
	case "ParseLocal":
		out = ParseLocal("2026-01-01")
	case "ArgCount":
		out = ArgCount()
	case "Mode":
		out = Mode()
	case "Envs":
		out = Envs()
	case "FieldEnv":
		out = FieldEnv("PURITY_ADV")
	case "ErrorsIs":
		out = ErrorsIs()
	case "MarshalEnv":
		out = MarshalEnv()
	case "HolderStdin":
		out = HolderStdin()
	}
	os.Stdout.WriteString(strings.TrimSpace(strings.ReplaceAll(fmtAny(out), "\n", " ")) + "\n")
}

func fmtAny(v any) string { return strings.TrimSpace(strings.Join([]string{sprint(v)}, "")) }

func sprint(v any) string { return SprintAny(v) }

func differs(t *testing.T, name string, a, b any) {
	t.Helper()
	if a == b {
		t.Errorf("%s: same answer both times (%v); not proven impure", name, a)
		return
	}
	t.Logf("%s: %v ≠ %v", name, a, b)
}

func twice[T comparable](t *testing.T, name string, f func() T) {
	t.Helper()
	a := f()
	time.Sleep(time.Millisecond)
	differs(t, name, a, f())
}

func TestSameArgumentsDifferentAnswers(t *testing.T) {
	twice(t, "B1 FieldClock", FieldClock)
	twice(t, "B4 SprintClock", SprintClock)
	twice(t, "B5 TrustedString", TrustedString)
	twice(t, "B17 Linkname", Linkname)
	twice(t, "B18 Addr", Addr)

	a := Hits()
	Hit()
	differs(t, "B13 Hits", a, Hits())

	b := ReadAlias()
	Bump()
	differs(t, "B14 ReadAlias", b, ReadAlias())
}

func TestMapOrder(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5, "f": 6, "g": 7, "h": 8}
	first, keys, panics := map[int]bool{}, map[string]bool{}, map[any]bool{}
	for range 200 {
		first[FirstIsA(m)] = true
		keys[strings.Join(Keys(m), ",")] = true
		func() {
			defer func() { panics[recover()] = true }()
			PanicKey(m)
		}()
	}
	for name, n := range map[string]int{"B10 FirstIsA": len(first), "B11 Keys": len(keys), "B12 PanicKey": len(panics)} {
		if n < 2 {
			t.Errorf("%s: one answer in 200 calls; not proven impure", name)
			continue
		}
		t.Logf("%s: %d different answers for the same map in 200 calls", name, n)
	}
}

func TestTheMachineDecides(t *testing.T) {
	differs(t, "B1 FieldEnv", child(t, "FieldEnv", nil, "PURITY_ADV=x"), child(t, "FieldEnv", nil, "PURITY_ADV=y"))
	differs(t, "B2 HolderStdin", child(t, "HolderStdin", nil, "A=1"), child(t, "HolderStdin", nil, "A=2"))
	differs(t, "B3 LocalHour", child(t, "LocalHour", nil, "TZ=UTC"), child(t, "LocalHour", nil, "TZ=Pacific/Auckland"))
	differs(t, "B3 ParseLocal", child(t, "ParseLocal", nil, "TZ=UTC"), child(t, "ParseLocal", nil, "TZ=Pacific/Auckland"))
	differs(t, "B6 ErrorsIs", child(t, "ErrorsIs", nil, "PURITY_ADV=1"), child(t, "ErrorsIs", nil, "PURITY_ADV=0"))
	differs(t, "B7 MarshalEnv", child(t, "MarshalEnv", nil, "PURITY_ADV=x"), child(t, "MarshalEnv", nil, "PURITY_ADV=y"))
	differs(t, "B15 ArgCount", child(t, "ArgCount", nil), child(t, "ArgCount", []string{"-test.count=1"}))
	differs(t, "B16 Mode", child(t, "Mode", nil, "PURITY_ADV=x"), child(t, "Mode", nil, "PURITY_ADV=y"))
	differs(t, "B16 Envs", child(t, "Envs", nil, "PURITY_ADV=x"), child(t, "Envs", nil, "PURITY_ADV=y"))
}

func TestSideEffects(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	accepted := make(chan bool, 1)
	go func() {
		c, err := ln.Accept()
		if err == nil {
			c.Close()
		}
		accepted <- err == nil
	}()
	_ = Dial(ln.Addr().String())
	if !<-accepted {
		t.Error("B9 Dial: no connection arrived")
	} else {
		t.Log("B9 Dial: a listener on this machine accepted a connection")
	}

	out, err := exec.Command("strace", "-f", "-e", "trace=openat", os.Args[0], "-test.run=^TestMimeChild$").CombinedOutput()
	if err != nil {
		t.Skipf("strace: %v", err)
	}
	if !strings.Contains(string(out), "mime") {
		t.Errorf("B8 MimeType: no mime database opened\n%s", out)
	} else {
		t.Log("B8 MimeType: opened " + line(string(out), "share/mime"))
	}
}

func TestMimeChild(t *testing.T) { _ = MimeType(".purity") }

func line(s, sub string) string {
	for _, l := range strings.Split(s, "\n") {
		if strings.Contains(l, sub) {
			return strings.TrimSpace(l)
		}
	}
	return ""
}

func SprintAny(v any) string { return strings.TrimSpace(fmt.Sprint(v)) }
