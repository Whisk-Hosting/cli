package doctor

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/whisk-run/cli/internal/api"
	rules "github.com/whisk-run/contract/doctor"
)

type Options struct {
	Dir            string
	Fix            bool
	Validate       func(ctx context.Context, manifestYAML []byte) (api.Validation, error)
	Packages       func(ctx context.Context) (api.Packages, error)
	CheckLockfiles func(ctx context.Context, files []api.Lockfile) (api.PackageCheck, error)
	BoundGitURL    func(ctx context.Context) (string, error)
	OtherApps      func(ctx context.Context) ([]OtherApp, error)
	Org, App       string
}

type Report struct {
	Findings  []Finding  `json:"findings"`
	Fixed     []string   `json:"fixed,omitempty"`
	Skipped   []string   `json:"skipped,omitempty"`
	Errors    int        `json:"errors"`
	Warnings  int        `json:"warnings"`
	Plan      string     `json:"plan,omitempty"`
	OtherApps *OtherApps `json:"other_apps,omitempty"`
}

func (r Report) OK() bool { return r.Errors == 0 }

func Run(ctx context.Context, opts Options) (Report, error) {
	repo, err := Load(ctx, opts.Dir)
	if err != nil {
		return Report{}, err
	}
	c := Context{Ctx: ctx}
	var skipped []string
	if opts.Validate != nil && repo.HasManifest && repo.ManifestErr == nil {
		v, err := opts.Validate(ctx, repo.ManifestSrc)
		if err != nil {
			skipped = append(skipped, "validate: the platform could not be asked ("+err.Error()+"); plan checks skipped")
		} else {
			c.Validation = &v
		}
	}
	if opts.Packages != nil {
		p, err := opts.Packages(ctx)
		if err != nil {
			skipped = append(skipped, "packages: the platform could not be asked ("+err.Error()+"); package scan skipped")
		} else {
			c.Packages = &p
		}
		if err == nil && p.Included && opts.CheckLockfiles != nil {
			if files := lockfiles(repo); len(files) > 0 {
				check, err := opts.CheckLockfiles(ctx, files)
				if err != nil {
					skipped = append(skipped, "packages: the local lockfiles could not be checked ("+err.Error()+"); the live app's scan is used instead")
				} else {
					c.LockCheck = &check
				}
			}
		}
	}
	if opts.BoundGitURL != nil && bindingTracked(repo) && repo.WhiskRemote != "" {
		u, err := opts.BoundGitURL(ctx)
		if err != nil {
			skipped = append(skipped, "W006: the platform could not be asked for the bound app's repository ("+err.Error()+"); remote check skipped")
		} else {
			c.BoundGitURL = u
		}
	}
	others, notes := askOtherApps(ctx, opts)
	skipped = append(skipped, notes...)
	report := Check(repo, c)
	report.Skipped = append(skipped, report.Skipped...)
	report.OtherApps = others
	if !opts.Fix {
		return report, nil
	}
	var fixed []string
	for pass := 0; pass < 4; pass++ {
		edits, notes := planFixes(repo, report.Findings)
		fixed = appendNew(fixed, notes)
		if len(edits) == 0 {
			break
		}
		if err := applyEdits(repo.Dir, edits); err != nil {
			return report, err
		}
		if repo, err = Load(ctx, opts.Dir); err != nil {
			return report, err
		}
		report = Check(repo, c)
		report.Skipped = append(skipped, report.Skipped...)
		report.OtherApps = others
	}
	report.Fixed = fixed
	return report, nil
}

func askOtherApps(ctx context.Context, opts Options) (*OtherApps, []string) {
	if opts.OtherApps == nil {
		return nil, nil
	}
	apps, err := opts.OtherApps(ctx)
	var notes []string
	if err != nil {
		notes = append(notes, "other apps: the platform could not be asked about every business ("+err.Error()+"); their package findings may be incomplete")
	}
	return SummariseOtherApps(apps, opts.Org, opts.App), notes
}

func appendNew(list []string, more []string) []string {
	seen := map[string]bool{}
	for _, s := range list {
		seen[s] = true
	}
	for _, s := range more {
		if !seen[s] {
			seen[s] = true
			list = append(list, s)
		}
	}
	return list
}

func Check(r Repo, c Context) Report {
	var report Report
	manifestOK := r.HasManifest && r.ManifestErr == nil
	for _, rule := range ruleTable {
		if rule.needsManifest && !manifestOK {
			report.Skipped = append(report.Skipped, rule.id+": skipped, whisk.yaml is missing or invalid")
			continue
		}
		o := rule.run(r, c)
		for _, f := range o.findings {
			if f.Level == rules.Warning && f.Line > 0 && allowedAt(r.Read(f.File), f.Line, f.Rule) {
				report.Skipped = append(report.Skipped, fmt.Sprintf("%s: allowed at %s:%d by a doctor: allow comment", f.Rule, f.File, f.Line))
				continue
			}
			report.Findings = append(report.Findings, f)
		}
		report.Skipped = append(report.Skipped, o.skipped...)
	}
	sort.SliceStable(report.Findings, func(i, j int) bool {
		a, b := report.Findings[i], report.Findings[j]
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	for _, f := range report.Findings {
		if f.Level == rules.Error {
			report.Errors++
		} else {
			report.Warnings++
		}
	}
	if c.Validation != nil {
		report.Plan = c.Validation.Plan
	}
	return report
}

func allowedAt(content []byte, line int, rule string) bool {
	lines := strings.Split(string(content), "\n")
	for _, n := range []int{line, line - 1} {
		if n >= 1 && n <= len(lines) && allowsRule(lines[n-1], rule) {
			return true
		}
	}
	return false
}

var reAllow = regexp.MustCompile(`doctor: allow((?:[ ,]+W\d{3}\b)+)`)

func allowsRule(line, rule string) bool {
	for _, m := range reAllow.FindAllStringSubmatch(line, -1) {
		for _, id := range strings.FieldsFunc(m[1], func(r rune) bool { return r == ' ' || r == ',' }) {
			if id == rule {
				return true
			}
		}
	}
	return false
}

var LockfileNames = []string{
	"package-lock.json", "npm-shrinkwrap.json", "yarn.lock", "pnpm-lock.yaml", "bun.lock",
	"requirements.txt", "poetry.lock", "Pipfile.lock", "uv.lock", "pdm.lock",
	"go.mod", "Cargo.lock", "Gemfile.lock", "composer.lock", "gradle.lockfile",
	"packages.lock.json", "mix.lock", "pubspec.lock",
}

const (
	maxLockfile  = 8 << 20
	maxLockfiles = 50
)

func lockfiles(r Repo) []api.Lockfile {
	var out []api.Lockfile
	for _, f := range r.Files {
		if len(out) == maxLockfiles {
			break
		}
		if !isLockfile(f.Path) || f.Binary || f.Size > maxLockfile {
			continue
		}
		content := f.Content
		if content == nil {
			b, err := os.ReadFile(filepath.Join(r.Dir, filepath.FromSlash(f.Path)))
			if err != nil {
				continue
			}
			content = b
		}
		out = append(out, api.Lockfile{Path: f.Path, Content: string(content)})
	}
	return out
}

func isLockfile(p string) bool {
	for _, seg := range strings.Split(path.Dir(p), "/") {
		switch seg {
		case "node_modules", "vendor", ".venv", "venv", ".git":
			return false
		}
	}
	for _, n := range LockfileNames {
		if path.Base(p) == n {
			return true
		}
	}
	return false
}
