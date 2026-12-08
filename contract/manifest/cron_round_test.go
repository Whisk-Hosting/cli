package manifest

import "testing"

func TestRoundCron(t *testing.T) {
	cases := map[string]bool{
		"0 * * * *":                   true,
		"30 9 * * 1-5":                true,
		"*/15 * * * *":                true,
		"*/5 * * * *":                 true,
		"TZ=America/Denver 0 6 * * *": true,
		"7 * * * *":                   false,
		"2-59/5 * * * *":              false,
		"* * * * *":                   false,
		"0,17 * * * *":                false,
		"not a cron":                  false,
	}
	for expr, want := range cases {
		if got := RoundCron(expr); got != want {
			t.Errorf("RoundCron(%q) = %v, want %v", expr, got, want)
		}
	}
}
