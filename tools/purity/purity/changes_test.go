package purity

import (
	"maps"
	"math"
	"slices"
	"testing"
)

func TestParseDiff(t *testing.T) {
	diff := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3 +3 @@ x\n-old\n+new\n" +
		"@@ -10,2 +11,3 @@\n+a\n+b\n+c\n@@ -20,4 +22,0 @@\n-gone\n" +
		"diff --git a/b/c.go b/b/c.go\n--- /dev/null\n+++ b/b/c.go\n@@ -0,0 +1,5 @@\n+x\n"
	got := parseDiff("/r", diff)
	want := changes{"/r/a.go": {{3, 3}, {11, 13}}, "/r/b/c.go": {{1, 5}}}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("got %v, want %v", got, want)
	}
	comments := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n" +
		"@@ -3 +3 @@\n-\tx := f() // why\n+\tx := f()\n" +
		"@@ -8,2 +8 @@\n-\t// a reason\n-\ty := \"//kept\"\n+\ty := \"//kept\"\n" +
		"@@ -12 +11 @@\n-\tz := 1 // why\n+\tz := 2\n"
	got = parseDiff("/r", comments)
	want = changes{"/r/a.go": {{11, 11}}}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWithUntracked(t *testing.T) {
	got := withUntracked(changes{"/r/a.go": {{3, 3}}}, "/r", "b/new.go\x00c.go\x00")
	want := changes{"/r/a.go": {{3, 3}}, "/r/b/new.go": {{1, math.MaxInt}}, "/r/c.go": {{1, math.MaxInt}}}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := withUntracked(changes{}, "/r", ""); len(got) != 0 {
		t.Errorf("nothing untracked gave %v", got)
	}
}

func TestTouches(t *testing.T) {
	c := changes{"/r/a.go": {{10, 12}}}
	cases := []struct {
		file       string
		start, end int
		want       bool
	}{
		{"/r/a.go", 1, 9, false},
		{"/r/a.go", 5, 10, true},
		{"/r/a.go", 12, 20, true},
		{"/r/a.go", 13, 20, false},
		{"/r/b.go", 1, 100, false},
	}
	for _, k := range cases {
		if got := c.touches(k.file, k.start, k.end); got != k.want {
			t.Errorf("touches(%s, %d, %d) = %v", k.file, k.start, k.end, got)
		}
	}
	if !changes(nil).touches("/r/x.go", 1, 1) {
		t.Error("no revision should report every function")
	}
}
