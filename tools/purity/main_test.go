package main

import (
	"slices"
	"testing"
)

func TestWithCommitsNamesTheAnalyzersFlag(t *testing.T) {
	cases := []struct{ in, want []string }{
		{[]string{"-since", "no-such-rev", "./..."}, []string{"-purity.since=no-such-rev", "./..."}},
		{[]string{"-since=no-such-rev", "./x"}, []string{"-purity.since=no-such-rev", "./x"}},
		{[]string{"--since=no-such-rev"}, []string{"-purity.since=no-such-rev"}},
		{[]string{"./..."}, []string{"./..."}},
	}
	for _, c := range cases {
		if got := withCommits(c.in); !slices.Equal(got, c.want) {
			t.Errorf("withCommits(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
