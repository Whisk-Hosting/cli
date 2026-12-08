package doctor

import (
	"fmt"
	"slices"

	rules "github.com/whisk-run/contract/doctor"
	"github.com/whisk-run/contract/manifest"
)

func w182(r Repo, _ Context) outcome {
	return outcome{findings: slices.Collect(func(yield func(Finding) bool) {
		for i, fn := range r.Manifest.Functions {
			if manifest.RoundCron(fn.Cron) && !yield(roundCronFinding(r, i, fn)) {
				return
			}
		}
	})}
}

func roundCronFinding(r Repo, i int, fn manifest.Function) Finding {
	return rules.NewFinding("W182", manifestFile, yamlLine(r.ManifestNode, fmt.Sprintf("/functions/%d/cron", i)),
		fmt.Sprintf("Function %s runs on %q, a round minute that every other app's schedule also starts on, so the platform starts it up to a minute late. Pick an odd minute, such as %q.", fn.Name, fn.Cron, "7 * * * *"))
}
