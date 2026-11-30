package supply

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/whisk-run/contract/run"
	"github.com/whisk-run/contract/run/runhttp"
)

// Options is how Check runs. The zero value checks the working tree against HEAD with the
// public registries and a week's wait.
type Options struct {
	// Dir is the repository; empty is the current directory.
	Dir string
	// Base is the commit the change is measured from; empty is HEAD.
	Base string
	// Head is the commit holding the change; empty is the working tree, untracked files included.
	Head string
	Days int
	Now  time.Time
	// The registries, each without a trailing slash; empty is the public one.
	NPM, GoProxy, PyPI string
	Client             *http.Client
	// Cache keeps the publish times already read; a version's never changes. Nil reads each.
	Cache *Cache
}

// Cache is the publish times a long-lived caller has read, by AgeKey, up to a size: a deploy
// asks only for versions no earlier deploy asked for.
type Cache struct {
	mu   sync.Mutex
	seen map[string]time.Time
	max  int
}

// NewCache keeps up to max publish times; past that it starts again from empty.
func NewCache(max int) *Cache { return &Cache{seen: map[string]time.Time{}, max: max} }

func (c *Cache) get(k string) (time.Time, bool) {
	if c == nil {
		return time.Time{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t, ok := c.seen[k]
	return t, ok
}

func (c *Cache) put(k string, t time.Time) {
	if c == nil || t.IsZero() {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.seen) >= c.max {
		c.seen = map[string]time.Time{}
	}
	c.seen[k] = t
}

// Result is what a check found.
type Result struct {
	Added    []Package `json:"added"`
	Problems []Problem `json:"problems"`
	Days     int       `json:"days"`
}

// Check reads the lockfiles at Base and at Head, asks the registries when each added version was
// published, and decides (Decide).
func Check(ctx context.Context, o Options) (Result, error) {
	if o.Days <= 0 {
		o.Days = DefaultDays
	}
	if o.Now.IsZero() {
		o.Now = time.Now()
	}
	// Paths are the repository's, wherever in it the check starts; a bare repository has no
	// top level and is already its own.
	bare, err := git(ctx, o.Dir, "rev-parse", "--is-bare-repository")
	if err != nil {
		return Result{}, err
	}
	if strings.TrimSpace(string(bare)) != "true" {
		top, err := git(ctx, o.Dir, "rev-parse", "--show-toplevel")
		if err != nil {
			return Result{}, err
		}
		o.Dir = strings.TrimSpace(string(top))
	}
	base := o.Base
	if base == "" {
		base = "HEAD"
	}
	before, err := treeFiles(ctx, o.Dir, base, IsLockfile)
	if err != nil {
		return Result{}, err
	}
	after, err := treeFiles(ctx, o.Dir, o.Head, IsLockfile)
	if err != nil {
		return Result{}, err
	}
	allowFiles, err := treeFiles(ctx, o.Dir, o.Head, func(p string) bool { return strings.HasPrefix(p, AllowDir+"/") })
	if err != nil {
		return Result{}, err
	}
	was, err := parseAll(before)
	if err != nil {
		return Result{}, fmt.Errorf("at %s: %w", base, err)
	}
	is, err := parseAll(after)
	if err != nil {
		return Result{}, err
	}
	added := Added(was, is)
	allow := Allowed(allowFiles)
	ages := Ages(ctx, o, Needs(added, allow))
	return Result{Added: added, Problems: Decide(added, ages, allow, o.Now, o.Days), Days: o.Days}, nil
}

func parseAll(files map[string][]byte) ([]Package, error) {
	var out []Package
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		ps, err := Parse(n, files[n])
		if err != nil {
			return nil, err
		}
		out = append(out, ps...)
	}
	return out, nil
}

// treeFiles is every file the filter keeps, at a commit, or in the working tree when rev is
// empty (tracked and untracked files git does not ignore).
func treeFiles(ctx context.Context, dir, rev string, keep func(string) bool) (map[string][]byte, error) {
	var list []byte
	var err error
	if rev == "" {
		list, err = git(ctx, dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	} else {
		list, err = git(ctx, dir, "ls-tree", "-r", "-z", "--name-only", rev)
	}
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, p := range strings.Split(string(list), "\x00") {
		if p == "" || !keep(p) {
			continue
		}
		var b []byte
		if rev == "" {
			b, err = os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
			if os.IsNotExist(err) {
				continue // deleted in the working tree, still in the index
			}
		} else {
			b, err = git(ctx, dir, "show", rev+":"+p)
		}
		if err != nil {
			return nil, err
		}
		out[p] = b
	}
	return out, nil
}

func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := run.Command(ctx, 2*time.Minute, "git", args...)
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out.Bytes(), nil
}

// Ages asks each ecosystem's registry when the packages were published, eight at a time. A
// package whose answer could not be read carries why, and Decide refuses it.
func Ages(ctx context.Context, o Options, ps []Package) map[string]Age {
	client := o.Client
	if client == nil {
		client = runhttp.Client(60 * time.Second)
	}
	reg := func(v, def string) string {
		if v == "" {
			return def
		}
		return strings.TrimSuffix(v, "/")
	}
	npm, goproxy, pypi := reg(o.NPM, "https://registry.npmjs.org"), reg(o.GoProxy, "https://proxy.golang.org"), reg(o.PyPI, "https://pypi.org")

	// npm answers every version of a package in one document, so each name is asked once.
	type ask struct {
		eco, name string
		versions  []string
	}
	byName := map[string]*ask{}
	var asks []*ask
	var mu sync.Mutex
	out := map[string]Age{}
	for _, p := range ps {
		if t, ok := o.Cache.get(AgeKey(p)); ok {
			out[AgeKey(p)] = Age{Published: t}
			continue
		}
		k := p.Ecosystem + " " + p.Name
		if p.Ecosystem != NPM {
			k += "@" + p.Version
		}
		a := byName[k]
		if a == nil {
			a = &ask{eco: p.Ecosystem, name: p.Name}
			byName[k] = a
			asks = append(asks, a)
		}
		a.versions = append(a.versions, p.Version)
	}
	set := func(eco, name, version string, t time.Time, err error) {
		mu.Lock()
		defer mu.Unlock()
		a := Age{Published: t}
		if err != nil {
			a.Err = err.Error()
		} else {
			o.Cache.put(eco+" "+name+"@"+version, t)
		}
		out[eco+" "+name+"@"+version] = a
	}
	_ = run.Each(ctx, 8, asks, func(ctx context.Context, a *ask) error {
		switch a.eco {
		case NPM:
			times, err := npmTimes(ctx, client, npm, a.name)
			for _, v := range a.versions {
				t, ok := times[v]
				if err == nil && !ok {
					set(a.eco, a.name, v, time.Time{}, fmt.Errorf("the npm registry lists no version %s of %s", v, a.name))
					continue
				}
				set(a.eco, a.name, v, t, err)
			}
		case Go:
			t, err := goTime(ctx, client, goproxy, a.name, a.versions[0])
			set(a.eco, a.name, a.versions[0], t, err)
		case PyPI:
			t, err := pypiTime(ctx, client, pypi, a.name, a.versions[0])
			set(a.eco, a.name, a.versions[0], t, err)
		}
		return nil
	})
	return out
}

func getJSON(ctx context.Context, client *http.Client, u string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	var last error
	for attempt := range 3 {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 2 * time.Second):
			}
		}
		resp, err := client.Do(req)
		if err != nil {
			last = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 256<<20))
		resp.Body.Close()
		switch {
		case err != nil:
			last = err
			continue
		case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
			return fmt.Errorf("%s answered %d: the registry does not have it", u, resp.StatusCode)
		case resp.StatusCode != http.StatusOK:
			last = fmt.Errorf("%s answered %d", u, resp.StatusCode)
			continue
		}
		if err := json.Unmarshal(body, v); err != nil {
			return fmt.Errorf("%s did not answer JSON: %w", u, err)
		}
		return nil
	}
	return last
}

func npmTimes(ctx context.Context, client *http.Client, registry, name string) (map[string]time.Time, error) {
	var doc struct {
		Time map[string]string `json:"time"`
	}
	if err := getJSON(ctx, client, registry+"/"+strings.Replace(url.PathEscape(name), "%40", "@", 1), &doc); err != nil {
		return nil, err
	}
	out := map[string]time.Time{}
	for v, s := range doc.Time {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			out[v] = t
		}
	}
	return out, nil
}

func goTime(ctx context.Context, client *http.Client, proxy, module, version string) (time.Time, error) {
	var info struct {
		Time time.Time `json:"Time"`
	}
	err := getJSON(ctx, client, proxy+"/"+goEscape(module)+"/@v/"+goEscape(version)+".info", &info)
	if err == nil && info.Time.IsZero() {
		// Some hosts (buf.build's generated modules) give the proxy no time; a pseudo-version
		// carries its commit's, the best there is.
		info.Time = PseudoTime(version)
	}
	return info.Time, err
}

// goEscape is the module proxy's case encoding: each capital letter as ! and its lower case.
func goEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsUpper(r) {
			b.WriteByte('!')
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

func pypiTime(ctx context.Context, client *http.Client, index, name, version string) (time.Time, error) {
	var doc struct {
		URLs []struct {
			Uploaded time.Time `json:"upload_time_iso_8601"`
		} `json:"urls"`
	}
	if err := getJSON(ctx, client, index+"/pypi/"+url.PathEscape(name)+"/"+url.PathEscape(version)+"/json", &doc); err != nil {
		return time.Time{}, err
	}
	// A version's files can go up over hours; the first is when it was published.
	var first time.Time
	for _, u := range doc.URLs {
		if !u.Uploaded.IsZero() && (first.IsZero() || u.Uploaded.Before(first)) {
			first = u.Uploaded
		}
	}
	if first.IsZero() {
		return first, fmt.Errorf("PyPI lists no files for %s %s", name, version)
	}
	return first, nil
}
