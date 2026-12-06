package doctor

import (
	"fmt"
	"slices"

	"github.com/whisk-run/cli/internal/stack"
	rules "github.com/whisk-run/contract/doctor"
	"github.com/whisk-run/contract/uismell"
)

const uiSmellCap = 20

func pageFile(f File) bool {
	return f.Content != nil && !f.Binary && !stack.IsTest(f.Path) && !stack.IsVendored(f.Path) && uismell.UI(f.Path)
}

func uiSmellFindings(files []File) []Finding {
	return slices.Collect(func(yield func(Finding) bool) {
		for _, f := range files {
			if !pageFile(f) {
				continue
			}
			for _, s := range uismell.File(string(f.Content)) {
				if !yield(rules.NewFinding("W181", f.Path, s.Line, fmt.Sprintf("%s has %s: %s. %s", f.Path, uismell.Says[s.Kind], s.Match, uismell.Fixes[s.Kind]))) {
					return
				}
			}
		}
	})
}

func w181(r Repo, _ Context) outcome {
	all := uiSmellFindings(r.Files)
	more := map[bool][]Finding{true: {rules.NewFinding("W181", "", 0, fmt.Sprintf("%d more places look the same; fix these and run doctor again.", len(all)-uiSmellCap))}}[len(all) > uiSmellCap]
	return outcome{findings: slices.Concat(all[:min(len(all), uiSmellCap)], more)}
}
