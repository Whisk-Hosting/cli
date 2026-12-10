package supply

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/whisk-run/contract/run"
)

type Options struct {
	Dir                string
	Base               string
	Head               string
	Days               int
	Now                time.Time
	NPM, GoProxy, PyPI string
	Crates             string
	Client             *http.Client
	Cache              *Cache
}

type Cache struct {
	mu   sync.Mutex
	seen map[string]time.Time
	max  int
}

func NewCache(max int) *Cache { return &Cache{seen: map[string]time.Time{}, max: max} }

type Result struct {
	Added    []Package `json:"added"`
	Problems []Problem `json:"problems"`
	Days     int       `json:"days"`
}

func Check(ctx context.Context, o Options) (Result, error) {
	if o.Days <= 0 {
		o.Days = DefaultDays
	}
	if o.Now.IsZero() {
		o.Now = time.Now()
	}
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
				continue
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
