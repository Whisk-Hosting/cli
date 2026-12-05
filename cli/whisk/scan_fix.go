package whisk

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"golang.org/x/mod/semver"

	"github.com/whisk-run/cli/internal/api"
	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract/run"
	"github.com/whisk-run/contract/supply"
)

type fixStep struct {
	Dir       string       `json:"dir"`
	Ecosystem string       `json:"ecosystem"`
	Lockfile  string       `json:"lockfile"`
	Packages  []fixPackage `json:"packages"`
	Commands  [][]string   `json:"commands"`
}

type fixPackage struct {
	Name     string `json:"name"`
	From     string `json:"from"`
	Fixed    string `json:"fixed"`
	ID       string `json:"id"`
	Severity string `json:"severity"`
}

func planScanFix(fs []api.PackageFinding) (steps []fixStep, skipped []api.PackageFinding) {
	byLock := map[string]*fixStep{}
	for _, f := range fs {
		if !f.Serious() {
			continue
		}
		eco, lock, ok := fixableAt(f)
		if !ok {
			skipped = append(skipped, f)
			continue
		}
		s := byLock[lock]
		if s == nil {
			s = &fixStep{Dir: path.Dir(lock), Ecosystem: eco, Lockfile: lock}
			byLock[lock] = s
		}
		p := fixPackage{Name: f.Package, From: f.Version, Fixed: f.Fixed, ID: f.ID, Severity: string(f.Severity)}
		if i := slices.IndexFunc(s.Packages, func(q fixPackage) bool { return q.Name == p.Name }); i >= 0 {
			if newerVersion(p.Fixed, s.Packages[i].Fixed) {
				s.Packages[i].Fixed = p.Fixed
			}
			s.Packages[i].ID += ", " + p.ID
			continue
		}
		s.Packages = append(s.Packages, p)
	}
	for _, s := range byLock {
		s.Commands = fixCommands(*s)
		steps = append(steps, *s)
	}
	sort.Slice(steps, func(i, j int) bool { return steps[i].Lockfile < steps[j].Lockfile })
	return steps, skipped
}

func fixableAt(f api.PackageFinding) (ecosystem, lockfile string, ok bool) {
	if f.Where != "source" || f.Path == "" || f.Fixed == "" {
		return "", "", false
	}
	p := path.Clean(strings.TrimPrefix(f.Path, "/"))
	if strings.HasPrefix(p, "../") {
		return "", "", false
	}
	switch path.Base(p) {
	case "package-lock.json":
		return supply.NPM, p, true
	case "go.mod", "go.sum":
		if f.Package == "stdlib" || f.Package == "toolchain" {
			return "", "", false
		}
		return supply.Go, path.Join(path.Dir(p), "go.mod"), true
	case "uv.lock":
		return supply.PyPI, p, true
	}
	return "", "", false
}

func fixCommands(s fixStep) [][]string {
	names := make([]string, len(s.Packages))
	for i, p := range s.Packages {
		names[i] = p.Name
	}
	switch s.Ecosystem {
	case supply.NPM:
		return [][]string{append([]string{"npm", "update", "--package-lock-only", "--ignore-scripts", "--no-audit", "--no-fund"}, names...)}
	case supply.Go:
		get := []string{"go", "get"}
		for _, p := range s.Packages {
			get = append(get, p.Name+"@"+goVersion(p.Fixed))
		}
		return [][]string{get, {"go", "mod", "tidy"}}
	case supply.PyPI:
		cmd := []string{"uv", "lock"}
		for _, n := range names {
			cmd = append(cmd, "--upgrade-package", n)
		}
		return [][]string{cmd}
	}
	return nil
}

func goVersion(v string) string {
	if strings.HasPrefix(v, "v") {
		return v
	}
	return "v" + v
}

func newerVersion(a, b string) bool {
	return semver.Compare(goVersion(a), goVersion(b)) > 0
}

func reachesFix(installed, fixed string) bool {
	return semver.Compare(goVersion(installed), goVersion(fixed)) >= 0
}

const allowFile = supply.AllowDir + "/security-fixes"

func allowLines(existing string, tooNew []supply.Package, why map[string]string) string {
	lines := map[string]string{}
	for _, l := range strings.Split(existing, "\n") {
		if f := strings.Fields(l); len(f) >= 2 && !strings.HasPrefix(f[0], "#") {
			lines[packageOf(f[0])] = strings.TrimSpace(l)
		}
	}
	for _, p := range tooNew {
		lines[p.Name] = p.Key() + " fixes " + why[p.Name]
	}
	names := make([]string, 0, len(lines))
	for n := range lines {
		names = append(names, n)
	}
	sort.Strings(names)
	out := "# Versions under a week old that fix a serious advisory, written by whisk scan --fix.\n"
	for _, n := range names {
		out += lines[n] + "\n"
	}
	return out
}

func packageOf(key string) string {
	if i := strings.LastIndex(key, "@"); i > 0 {
		return key[:i]
	}
	return key
}

func gitignoreKeepsAllow(gi string) (string, bool) {
	lines := strings.Split(gi, "\n")
	changed := false
	for i, l := range lines {
		switch strings.TrimSpace(l) {
		case ".whisk", ".whisk/", "/.whisk", "/.whisk/":
			lines[i] = strings.TrimSuffix(strings.TrimSpace(l), "/") + "/*\n!" + supply.AllowDir + "/"
			changed = true
		}
	}
	return strings.Join(lines, "\n"), changed
}

const fixWindow = 10 * time.Minute

type scanFixResult struct {
	Fixed    []fixPackage         `json:"fixed"`
	NotFixed []fixPackage         `json:"not_fixed"`
	Allowed  []string             `json:"allowed"`
	Skipped  []api.PackageFinding `json:"skipped"`
	Problems []supply.Problem     `json:"problems"`
	Changed  bool                 `json:"changed"`
}

func scanFix(ctx context.Context, dir string, steps []fixStep, skipped []api.PackageFinding, progress func(string, ...any)) (scanFixResult, error) {
	res := scanFixResult{Fixed: []fixPackage{}, NotFixed: []fixPackage{}, Allowed: []string{}, Skipped: skipped, Problems: []supply.Problem{}}
	why := map[string]string{}
	for _, s := range steps {
		fixed, notFixed, err := runFixStep(ctx, dir, s, progress)
		if err != nil {
			return res, err
		}
		for _, p := range fixed {
			why[p.Name] = p.ID + " (" + p.Severity + ")"
		}
		res.Fixed = append(res.Fixed, fixed...)
		res.NotFixed = append(res.NotFixed, notFixed...)
	}
	if len(res.Fixed) == 0 {
		return res, nil
	}
	res.Changed = true
	allowed, problems, err := allowTooNew(ctx, dir, why)
	res.Allowed, res.Problems = append(res.Allowed, allowed...), append(res.Problems, problems...)
	return res, err
}

func runFixStep(ctx context.Context, dir string, s fixStep, progress func(string, ...any)) (fixed, notFixed []fixPackage, err error) {
	for _, c := range s.Commands {
		progress("scan: %s in %s", strings.Join(c, " "), s.Dir)
		cmd := run.Command(ctx, fixWindow, c[0], c[1:]...)
		cmd.Dir = filepath.Join(dir, filepath.FromSlash(s.Dir))
		if out, err := cmd.CombinedOutput(); err != nil {
			return nil, nil, output.New("SCAN_FIX_FAILED", fmt.Sprintf("%s in %s failed: %s", strings.Join(c, " "), s.Dir, lastOutput(string(out), err)),
				"Fix what the package manager says, or move the package by hand, then run whisk scan --fix again.", map[string]any{"dir": s.Dir, "command": c})
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(installedIn(s))))
	if err != nil {
		return nil, nil, output.New("SCAN_FIX_FAILED", "The lockfile "+installedIn(s)+" could not be read after the update: "+err.Error(),
			"Run whisk scan --fix in the app's directory.", nil)
	}
	installed, err := supply.Parse(installedIn(s), b)
	if err != nil {
		return nil, nil, output.New("SCAN_FIX_FAILED", err.Error(), "Run whisk scan --fix in the app's directory.", nil)
	}
	for _, p := range s.Packages {
		if got := oldestInstalled(installed, p.Name); got != "" && reachesFix(got, p.Fixed) {
			fixed = append(fixed, p)
		} else {
			notFixed = append(notFixed, p)
		}
	}
	return fixed, notFixed, nil
}

func oldestInstalled(installed []supply.Package, name string) string {
	got := ""
	for _, q := range installed {
		if q.Name == name && (got == "" || newerVersion(got, q.Version)) {
			got = q.Version
		}
	}
	return got
}

func allowTooNew(ctx context.Context, dir string, why map[string]string) (allowed []string, problems []supply.Problem, err error) {
	check, err := supply.Check(ctx, supply.Options{Dir: dir})
	if err != nil {
		return nil, nil, output.New("PACKAGE_AGE_UNKNOWN", "The new versions' ages could not be read: "+err.Error(), "Run whisk packages check to see which, then whisk scan --fix again.", nil)
	}
	tooNew := []supply.Package{}
	for _, p := range check.Problems {
		if _, fixing := why[p.Package.Name]; fixing && p.Code == supply.CodeTooNew {
			tooNew = append(tooNew, p.Package)
			continue
		}
		problems = append(problems, p)
	}
	if len(tooNew) == 0 {
		return nil, problems, nil
	}
	file := filepath.Join(dir, filepath.FromSlash(allowFile))
	old, _ := os.ReadFile(file)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return nil, problems, err
	}
	if err := os.WriteFile(file, []byte(allowLines(string(old), tooNew, why)), 0o644); err != nil {
		return nil, problems, err
	}
	for _, p := range tooNew {
		allowed = append(allowed, p.Key())
	}
	return allowed, problems, keepAllowCommitted(dir)
}

func keepAllowCommitted(dir string) error {
	gi := filepath.Join(dir, ".gitignore")
	b, err := os.ReadFile(gi)
	if err != nil {
		return nil
	}
	if next, changed := gitignoreKeepsAllow(string(b)); changed {
		return os.WriteFile(gi, []byte(next), 0o644)
	}
	return nil
}

func installedIn(s fixStep) string {
	if s.Ecosystem == supply.Go {
		return path.Join(s.Dir, "go.sum")
	}
	return s.Lockfile
}

func lastOutput(out string, err error) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if l := strings.TrimSpace(lines[len(lines)-1]); l != "" {
		return l
	}
	return err.Error()
}

func printScanFix(w io.Writer, r scanFixResult) {
	if len(r.Fixed)+len(r.NotFixed)+len(r.Skipped) == 0 {
		fmt.Fprintln(w, "Nothing serious to fix in the app's own packages.")
		return
	}
	for _, p := range r.Fixed {
		fmt.Fprintf(w, "fixed: %s %s, needs %s or later (%s)\n", p.Name, p.From, p.Fixed, p.ID)
	}
	for _, a := range r.Allowed {
		fmt.Fprintf(w, "let past the week's wait in %s: %s\n", allowFile, a)
	}
	for _, p := range r.NotFixed {
		fmt.Fprintf(w, "not fixed: %s %s needs %s, which no dependent's range allows; raise the package that brings it in (%s)\n", p.Name, p.From, p.Fixed, p.ID)
	}
	for _, f := range r.Skipped {
		where := f.Path
		if where == "" {
			where = string(f.Where)
		}
		fmt.Fprintf(w, "for you: %s %s in %s needs %s (%s)\n", f.Package, f.Version, where, f.Fixed, f.ID)
	}
	for _, p := range r.Problems {
		fmt.Fprintf(w, "deploy would refuse: %s %s: %s\n", p.Code, p.Package.Key(), p.Reason)
	}
	if r.Changed {
		fmt.Fprintln(w, "Commit the changed files, deploy, then run whisk scan --now.")
	}
}
