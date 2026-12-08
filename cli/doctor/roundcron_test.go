package doctor

import (
	"strings"
	"testing"
)

func TestRoundCronWarns(t *testing.T) {
	cases := map[string]bool{"0 6 * * *": true, "*/15 * * * *": true, "7 6 * * *": false, "2-59/5 * * * *": false}
	for cron, want := range cases {
		files := map[string]string{
			"whisk.yaml":       strings.ReplaceAll(passing["whisk.yaml"], `cron: "7 6 * * *"`, `cron: "`+cron+`"`),
			"src/functions.ts": strings.ReplaceAll(passing["src/functions.ts"], `cron: "7 6 * * *"`, `cron: "`+cron+`"`),
		}
		if got := has(runDoctor(t, with(passing, files), false), "W182"); got != want {
			t.Errorf("W182 for %q = %v, want %v", cron, got, want)
		}
	}
}
