//whisk:pure

// Package supply is the wait on new package versions: a version a change adds to a lockfile must
// have been published for a week before it lands, must come from its ecosystem's registry, and
// (on npm) must carry the hash the install checks. A poisoned release is usually found and pulled
// within hours or days of going up; a week's wait means Whisk, its products and any app that runs
// the check take a version only once others have had it in their hands. This file is the pure
// half, table-tested: reading lockfiles, what a change adds, and the decision. check.go is the
// shell that reads git and the registries.
package supply

import (
	"bufio"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
)

// The ecosystems, as OSV names them.
const (
	NPM  = "npm"
	Go   = "Go"
	PyPI = "PyPI"
)

// DefaultDays is how long a version waits after it is published.
const DefaultDays = 7

// AllowDir holds the exceptions, one file each (Allowed).
const AllowDir = ".whisk/new-packages"

// The codes a problem carries (contract/errors.md).
const (
	CodeTooNew     = "PACKAGE_TOO_NEW"
	CodeSource     = "PACKAGE_SOURCE_UNTRUSTED"
	CodeNoHash     = "PACKAGE_UNVERIFIED"
	CodeAgeUnknown = "PACKAGE_AGE_UNKNOWN"
)

// Package is one version a lockfile installs.
type Package struct {
	Ecosystem string `json:"ecosystem"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	// Source is where it is fetched from when that is not the ecosystem's registry: a git
	// address, a URL or a path. Empty for the registry.
	Source string `json:"source,omitempty"`
	// NoHash is an npm entry without the integrity hash npm checks the download against.
	NoHash   bool   `json:"no_hash,omitempty"`
	Lockfile string `json:"lockfile"`
}

// Key is the package's name and version, the way an exception names it.
func (p Package) Key() string { return p.Name + "@" + p.Version }

// IsLockfile is whether the file at the path is a lockfile the check reads.
func IsLockfile(p string) bool {
	switch path.Base(p) {
	case "package-lock.json", "go.sum", "go.work.sum", "uv.lock":
		return true
	}
	return false
}

// Parse reads a lockfile by its name.
func Parse(file string, b []byte) ([]Package, error) {
	switch path.Base(file) {
	case "package-lock.json":
		return ParseNPM(file, b)
	case "go.sum", "go.work.sum":
		return ParseGoSum(file, b), nil
	case "uv.lock":
		return ParseUV(file, b), nil
	}
	return nil, fmt.Errorf("%s is not a lockfile the check reads", file)
}

// npmRegistry is where an npm entry resolved from the registry was fetched.
const npmRegistry = "https://registry.npmjs.org/"

// ParseNPM reads a package-lock.json of version 2 or 3: every installed package, skipping the
// project itself, the workspace's own folders (links) and what a package bundles inside itself.
func ParseNPM(file string, b []byte) ([]Package, error) {
	var lock struct {
		Packages map[string]struct {
			Name      string `json:"name"`
			Version   string `json:"version"`
			Resolved  string `json:"resolved"`
			Integrity string `json:"integrity"`
			Link      bool   `json:"link"`
			InBundle  bool   `json:"inBundle"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(b, &lock); err != nil {
		return nil, fmt.Errorf("%s is not JSON: %w", file, err)
	}
	out := []Package{}
	for key, e := range lock.Packages {
		i := strings.LastIndex(key, "node_modules/")
		if i < 0 || e.Link || e.InBundle {
			continue
		}
		name := e.Name
		if name == "" {
			name = key[i+len("node_modules/"):]
		}
		p := Package{Ecosystem: NPM, Name: name, Version: e.Version, Lockfile: file}
		if !strings.HasPrefix(e.Resolved, npmRegistry) {
			p.Source = e.Resolved
			if p.Source == "" {
				p.Source = "(no address)"
			}
		}
		p.NoHash = e.Integrity == ""
		out = append(out, p)
	}
	return Unique(out), nil
}

// ParseGoSum reads a go.sum: each module whose code a build downloads. A line for a go.mod alone
// is only read to choose versions, and its code never runs.
func ParseGoSum(file string, b []byte) []Package {
	out := []Package{}
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 3 || strings.HasSuffix(f[1], "/go.mod") {
			continue
		}
		out = append(out, Package{Ecosystem: Go, Name: f[0], Version: f[1], Lockfile: file})
	}
	return Unique(out)
}

// ParseUV reads a uv.lock: each [[package]] and its source. The project itself and the folders
// of its workspace (virtual, editable, directory) are its own code, not something installed.
func ParseUV(file string, b []byte) []Package {
	out := []Package{}
	var cur *Package
	own := false
	flush := func() {
		if cur != nil && cur.Name != "" && !own {
			out = append(out, *cur)
		}
		cur, own = nil, false
	}
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			if line == "[[package]]" {
				flush()
				cur = &Package{Ecosystem: PyPI, Lockfile: file}
				continue
			}
			// Another table ends the package's own keys.
			if cur != nil && !strings.HasPrefix(line, "[package.") {
				flush()
			}
			continue
		}
		if cur == nil {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch k {
		case "name":
			cur.Name = strings.Trim(v, `"`)
		case "version":
			cur.Version = strings.Trim(v, `"`)
		case "source":
			kind, addr := uvSource(v)
			switch kind {
			case "registry":
				if addr != "https://pypi.org/simple" {
					cur.Source = addr
				}
			case "virtual", "editable", "directory":
				own = true
			default:
				cur.Source = kind + " " + addr
			}
		}
	}
	flush()
	return Unique(out)
}

// uvSource reads `{ registry = "https://pypi.org/simple" }` as its kind and address.
func uvSource(v string) (kind, addr string) {
	v = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(v, "{"), "}"))
	k, a, _ := strings.Cut(v, "=")
	a = strings.TrimSpace(a)
	if i := strings.Index(a, `"`); i == 0 {
		if j := strings.Index(a[1:], `"`); j >= 0 {
			a = a[1 : j+1]
		}
	}
	return strings.TrimSpace(k), a
}

// Unique is the packages once each, sorted by ecosystem, name, version and lockfile.
func Unique(ps []Package) []Package {
	seen := map[Package]bool{}
	out := make([]Package, 0, len(ps))
	for _, p := range ps {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Ecosystem != b.Ecosystem {
			return a.Ecosystem < b.Ecosystem
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.Version != b.Version {
			return a.Version < b.Version
		}
		return a.Lockfile < b.Lockfile
	})
	return out
}

// Added is what after installs that before did not, by ecosystem, name and version, wherever
// in the repository: a version another lockfile already had is not new to the repository. Each
// is listed once, at the first lockfile that adds it.
func Added(before, after []Package) []Package {
	had := map[string]bool{}
	for _, p := range before {
		had[p.Ecosystem+" "+p.Key()] = true
	}
	out := []Package{}
	seen := map[string]bool{}
	for _, p := range Unique(after) {
		k := p.Ecosystem + " " + p.Key()
		if had[k] || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, p)
	}
	return out
}

// Allowed reads the exception files: each line names name@version and why, as
//
//	next@16.2.4  fixes CVE-2026-1234, which our login page is open to
//
// Blank lines and lines starting # are skipped. A line without a reason is no exception: the
// reason is what lets the next person judge it. The answer maps name@version to its reason.
func Allowed(files map[string][]byte) map[string]string {
	out := map[string]string{}
	for _, b := range files {
		sc := bufio.NewScanner(strings.NewReader(string(b)))
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			f := strings.Fields(line)
			if len(f) < 2 || !strings.Contains(strings.TrimPrefix(f[0], "@"), "@") {
				continue
			}
			out[f[0]] = strings.Join(f[1:], " ")
		}
	}
	return out
}

// Problem is one added package the check refuses.
type Problem struct {
	Code    string  `json:"code"`
	Package Package `json:"package"`
	// Published is when the version went up, for PACKAGE_TOO_NEW.
	Published time.Time `json:"published,omitzero"`
	// Ready is when it has waited long enough, for PACKAGE_TOO_NEW.
	Ready  time.Time `json:"ready,omitzero"`
	Reason string    `json:"reason,omitempty"`
}

// Age is what the registry said of one version: when it was published, or why that is unknown.
type Age struct {
	Published time.Time
	Err       string
}

// Needs is the added packages whose publish time the decision needs: those from the registry,
// with a hash, that no exception names.
func Needs(added []Package, allow map[string]string) []Package {
	out := []Package{}
	for _, p := range added {
		if p.Source == "" && !p.NoHash && allow[p.Key()] == "" {
			out = append(out, p)
		}
	}
	return out
}

// Decide is the problems among the added packages. ages is keyed by ecosystem and name@version,
// as AgeKey makes it. An exception lets a version through the wait, never past the registry or
// the hash: a fix that cannot wait a week still comes from the registry, checked.
func Decide(added []Package, ages map[string]Age, allow map[string]string, now time.Time, days int) []Problem {
	if days <= 0 {
		days = DefaultDays
	}
	wait := time.Duration(days) * 24 * time.Hour
	out := []Problem{}
	for _, p := range added {
		switch {
		case p.Source != "":
			out = append(out, Problem{Code: CodeSource, Package: p, Reason: "fetched from " + p.Source + " instead of the registry"})
			continue
		case p.NoHash:
			out = append(out, Problem{Code: CodeNoHash, Package: p, Reason: "the lockfile has no integrity hash for it"})
			continue
		case allow[p.Key()] != "":
			continue
		}
		a, ok := ages[AgeKey(p)]
		switch {
		case !ok || a.Published.IsZero():
			why := a.Err
			if why == "" {
				why = "the registry did not say when it was published"
			}
			out = append(out, Problem{Code: CodeAgeUnknown, Package: p, Reason: why})
		case now.Sub(a.Published) < wait:
			out = append(out, Problem{Code: CodeTooNew, Package: p, Published: a.Published, Ready: a.Published.Add(wait),
				Reason: fmt.Sprintf("published %s, under %d days ago", a.Published.UTC().Format(time.RFC3339), days)})
		}
	}
	return out
}

var pseudo = regexp.MustCompile(`-(?:0\.)?(\d{14})-[0-9a-f]{12}(?:\.\d+)?$`)

// PseudoTime is the commit time a Go pseudo-version carries, as in
// v1.31.0-20230802163732-1c33ebd9ecfa.1, or the zero time for a version that is not one.
func PseudoTime(version string) time.Time {
	m := pseudo.FindStringSubmatch(version)
	if m == nil {
		return time.Time{}
	}
	t, err := time.Parse("20060102150405", m[1])
	if err != nil {
		return time.Time{}
	}
	return t
}

// Worst is the most serious of the problems: a package from outside its registry, then one
// without its hash, one too new, one whose age is unknown. problems must not be empty.
func Worst(problems []Problem) Problem {
	rank := map[string]int{CodeSource: 0, CodeNoHash: 1, CodeTooNew: 2, CodeAgeUnknown: 3}
	top := problems[0]
	for _, p := range problems[1:] {
		if rank[p.Code] < rank[top.Code] {
			top = p
		}
	}
	return top
}

// AgeKey is the key of a version in Decide's ages.
func AgeKey(p Package) string { return p.Ecosystem + " " + p.Key() }

// Message is the problems as lines a person or an agent reads, then what to do.
func Message(problems []Problem, days int) string {
	if days <= 0 {
		days = DefaultDays
	}
	if len(problems) == 0 {
		return ""
	}
	var b strings.Builder
	for _, p := range problems {
		fmt.Fprintf(&b, "%s: %s %s in %s: %s.", p.Code, p.Package.Ecosystem, p.Package.Key(), p.Package.Lockfile, p.Reason)
		if !p.Ready.IsZero() {
			fmt.Fprintf(&b, " It can land from %s.", p.Ready.UTC().Format(time.RFC3339))
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "Fix: pick a version published at least %d days ago (npm: npm install NAME@VERSION; "+
		"Go: go get MODULE@VERSION; uv: uv add NAME==VERSION), from the registry, and commit the lockfile. "+
		"Only when a newer version fixes a hole the code is open to and cannot wait, add a file under %s/ "+
		"with the line `NAME@VERSION why it cannot wait`; it lets that version past the wait alone.\n", days, AllowDir)
	return b.String()
}
