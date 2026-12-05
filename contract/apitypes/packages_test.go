package apitypes

import "testing"

func TestPackageReachNotCalled(t *testing.T) {
	for _, tc := range []struct {
		reach PackageReach
		want  bool
	}{
		{ReachNotCalled, true},
		{ReachCalled, false},
		{ReachUnknown, false},
		{"", false},
		{"Not_Called", false},
	} {
		if got := tc.reach.NotCalled(); got != tc.want {
			t.Errorf("%q.NotCalled() = %v, want %v", tc.reach, got, tc.want)
		}
	}
}
