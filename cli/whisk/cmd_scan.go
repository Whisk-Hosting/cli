package whisk

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/whisk-run/cli/internal/api"
	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
)

// scanCmd is whisk scan (CLI.md §5, CONTROL-PLANE.md §6.28): the app's packages checked against
// public vulnerability lists, with the version that fixes each finding.
func scanCmd(s *session) *cobra.Command {
	var now, all, fix bool
	c := &cobra.Command{
		Use:   "scan",
		Short: "Known vulnerabilities in the live app's packages and the versions that fix them (Business plan)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if all && now {
				return output.New("INVALID_REQUEST", "--all and --now cannot be used together.",
					"Run whisk scan --now in one app's directory, or whisk scan --all to list every app's findings.", nil)
			}
			if all && fix {
				return output.New("INVALID_REQUEST", "--all and --fix cannot be used together.",
					"Run whisk scan --fix in one app's directory, the repository its code comes from.", nil)
			}
			if all {
				return scanAll(s)
			}
			org, app, err := s.target()
			if err != nil {
				return err
			}
			client, _, err := s.client()
			if err != nil {
				return wrap(err)
			}
			if now {
				queued, err := api.Call(s.ctx, client, endpoints.ScanPackages, org, app)
				if err != nil {
					return wrap(err)
				}
				s.printer.Progress("scan: checking %s's packages (%s)", app, queued.ID)
				done, err := followScan(s.ctx, client, org, app, queued.ID, scanEvery, 10*time.Minute)
				if err != nil {
					return wrap(err)
				}
				if done.Status != "done" {
					return output.New("PLATFORM_UNAVAILABLE", "The package check "+done.ID+" ended "+string(done.Status)+": "+orDash(done.Error),
						"Run whisk scan --now again later; whisk scan shows the newest check that finished.", map[string]any{"id": done.ID, "status": done.Status})
				}
			}
			p, err := api.Call(s.ctx, client, endpoints.GetPackages, org, app)
			if err != nil {
				return wrap(err)
			}
			if fix {
				return scanFixApp(s, org, app, p)
			}
			result := map[string]any{"org": org, "app": app, "included": p.Included, "scan": p.Scan, "pending": p.Pending}
			if !p.Included {
				result["note"] = scanNotIncluded
			}
			s.printer.Result(result, func(w io.Writer) { printPackages(s.printer, w, app, p) })
			return nil
		},
	}
	c.Flags().BoolVar(&now, "now", false, "check the live build again now and wait for the result")
	c.Flags().BoolVar(&fix, "fix", false, "move each serious finding in the app's own lockfiles to the version that fixes it, here, for you to commit and deploy")
	c.Flags().BoolVar(&all, "all", false, "list the packages to upgrade in every app you can deploy, in every business")
	return c
}

// scanEvery is how often --now asks after its check.
var scanEvery = 3 * time.Second

const scanNotIncluded = "Package scanning is included in the Business plan."

// followScan asks after a check until it ends or the wait runs out.
func followScan(ctx context.Context, client *api.Client, org, app, id string, every, limit time.Duration) (api.PackageScan, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	for {
		p, err := api.Call(ctx, client, endpoints.GetPackageScan, org, app, id)
		if err != nil {
			return p, err
		}
		switch p.Status {
		case "done", "failed", "skipped":
			return p, nil
		case apitypes.ScanQueued, apitypes.ScanRunning:
			// Nothing to do for these.
		}
		select {
		case <-ctx.Done():
			return p, output.New("PLATFORM_UNAVAILABLE", "The package check "+id+" has not finished.",
				"Run whisk scan in a few minutes for its result.", map[string]any{"id": id, "status": p.Status})
		case <-time.After(every):
		}
	}
}

// scanSummary is a scan's counts in words: "2 to fix now, 14 in all (1 critical, 1 high, ...)",
// then how many were set aside as not called by the app's code.
func scanSummary(c api.PackageCounts) string {
	aside := ""
	if c.NotCalled > 0 {
		aside = fmt.Sprintf("%d not called by your code", c.NotCalled)
	}
	switch {
	case c.Total() == 0 && aside == "":
		return "no known vulnerabilities"
	case c.Total() == 0:
		return "no known vulnerabilities your code calls; " + aside
	case aside != "":
		aside = "; " + aside
	}
	parts := []string{}
	for _, p := range []struct {
		n    int
		word string
	}{{c.Critical, "critical"}, {c.High, "high"}, {c.Medium, "medium"}, {c.Low, "low"}, {c.Unknown, "unknown"}} {
		if p.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", p.n, p.word))
		}
	}
	return fmt.Sprintf("%d to fix now, %d in all (%s)%s", c.Attention, c.Total(), strings.Join(parts, ", "), aside)
}

// splitByReach is a scan's findings in two lists, each in the scan's order: the ones the app's
// code may call, and the ones set aside because call analysis found no call
// (apitypes.PackageReach.NotCalled).
func splitByReach(fs []api.PackageFinding) (called, notCalled []api.PackageFinding) {
	for _, f := range fs {
		if f.Reach.NotCalled() {
			notCalled = append(notCalled, f)
		} else {
			called = append(called, f)
		}
	}
	return called, notCalled
}

// findingRows is the table's rows for findings.
func findingRows(fs []api.PackageFinding) [][]string {
	rows := make([][]string, len(fs))
	for i, f := range fs {
		where := f.Path
		if where == "" {
			where = string(f.Where)
		}
		rows[i] = []string{string(f.Severity), f.Package, f.Version, orDash(f.Fixed), f.ID, where}
	}
	return rows
}

var findingHeader = []string{"SEVERITY", "PACKAGE", "INSTALLED", "FIXED IN", "ID", "FOUND IN"}

// printPackages is the human view: the summary, a row per finding, and what to do.
func printPackages(p output.Printer, w io.Writer, app string, pk api.Packages) {
	if !pk.Included {
		fmt.Fprintln(w, scanNotIncluded)
		return
	}
	if pk.Pending != nil {
		fmt.Fprintf(w, "A check is %s (%s).\n", pk.Pending.Status, pk.Pending.ID)
	}
	if pk.Scan == nil {
		fmt.Fprintf(w, "No check of %s has finished yet. It runs after each production deploy and daily.\n", app)
		return
	}
	sc := pk.Scan
	fmt.Fprintf(w, "%s: %s. Checked %s on %s.\n", app, scanSummary(sc.Counts), at(sc.FinishedAt), short(sc.CommitSHA))
	called, notCalled := splitByReach(sc.Findings)
	if len(called) > 0 {
		p.Table(w, findingHeader, findingRows(called))
		if sc.Counts.Total() > len(called) {
			fmt.Fprintf(w, "The %d most serious of %d are shown.\n", len(called), sc.Counts.Total())
		}
		fmt.Fprintln(w, "Update each package to its FIXED IN version or newer (a base image package by moving to a newer base image), deploy, then run whisk scan --now.")
	}
	if len(notCalled) > 0 {
		fmt.Fprintln(w, "\nNot called by your code: call analysis found no call to the vulnerable part, so these need no action now. Update them when convenient.")
		p.Table(w, findingHeader, findingRows(notCalled))
		if sc.Counts.NotCalled > len(notCalled) {
			fmt.Fprintf(w, "%d of %d are shown.\n", len(notCalled), sc.Counts.NotCalled)
		}
	}
}

// packagesLine is whisk status's line about the newest check, or "" when there is nothing to say.
func packagesLine(pk api.Packages) string {
	if !pk.Included || pk.Scan == nil {
		return ""
	}
	if pk.Scan.Counts.Attention == 0 {
		return "packages: nothing to fix now (whisk scan lists all)"
	}
	return fmt.Sprintf("packages: %d known vulnerabilit%s to fix now; run whisk scan", pk.Scan.Counts.Attention, map[bool]string{true: "y", false: "ies"}[pk.Scan.Counts.Attention == 1])
}

// scanFixApp is whisk scan --fix: the newest finished check's serious findings moved in the
// working tree.
func scanFixApp(s *session, org, app string, p api.Packages) error {
	if !p.Included || p.Scan == nil {
		return output.New("SCAN_FIX_FAILED", "There is no finished check of "+app+"'s packages to fix from.",
			"Run whisk scan --now --fix once the app's plan includes package scanning.", map[string]any{"included": p.Included})
	}
	steps, skipped := planScanFix(p.Scan.Findings)
	r, err := scanFix(s.ctx, s.env.Dir, steps, skipped, s.printer.Progress)
	if err != nil {
		return err
	}
	s.printer.Result(map[string]any{"org": org, "app": app, "scan": p.Scan.ID, "fix": r}, func(w io.Writer) { printScanFix(w, r) })
	return nil
}
