package doctor

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	gitignore "github.com/sabhiram/go-gitignore"
	"gopkg.in/yaml.v3"

	"github.com/whisk-run/cli/internal/config"
	"github.com/whisk-run/cli/internal/stack"
	"github.com/whisk-run/cli/internal/textenc"
	"github.com/whisk-run/contract/manifest"
	"github.com/whisk-run/contract/run"
)

type File struct {
	Path    string
	Content []byte
	Tracked bool
	Size    int64
	Binary  bool
	Head    []byte
	UTF16   bool
}

type Repo struct {
	Dir   string
	Files []File
	IsGit bool
	GitOK bool
	Stack stack.Stack

	ManifestSrc  []byte
	ManifestNode *yaml.Node
	Manifest     manifest.Manifest
	ManifestErr  error
	HasManifest  bool

	Binding     *config.Binding
	WhiskRemote string
	Fork        *Fork
	ForkErr     string
	Undeployed  []string
}

const contentCap = 4 << 20

const headSize = 16

func Load(ctx context.Context, dir string) (Repo, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Repo{}, err
	}
	r := Repo{Dir: abs}
	if _, err := os.Stat(filepath.Join(abs, ".git")); err == nil {
		r.IsGit = true
	}
	if _, err := exec.LookPath("git"); err == nil {
		r.GitOK = true
	}
	paths, tracked, err := listFiles(ctx, r)
	if err != nil {
		return r, err
	}
	for _, p := range paths {
		f := File{Path: p, Tracked: tracked[p]}
		info, err := os.Lstat(filepath.Join(abs, filepath.FromSlash(p)))
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		f.Size = info.Size()
		if f.Size <= contentCap {
			content, err := os.ReadFile(filepath.Join(abs, filepath.FromSlash(p)))
			if err == nil {
				decoded := textenc.Decode(content)
				f.UTF16 = len(content) >= 2 && (content[0] == 0xFF && content[1] == 0xFE || content[0] == 0xFE && content[1] == 0xFF)
				content = decoded
				if isBinary(content) {
					f.Binary = true
					f.Head = content[:min(len(content), headSize)]
				} else {
					f.Content = content
				}
			}
		}
		r.Files = append(r.Files, f)
	}
	sort.Slice(r.Files, func(i, j int) bool { return r.Files[i].Path < r.Files[j].Path })
	r.Stack = stack.Detect(paths, func(p string) []byte { return r.Read(p) })
	if src := r.Read("whisk.yaml"); src != nil {
		r.HasManifest = true
		r.ManifestSrc = src
		var node yaml.Node
		if err := yaml.Unmarshal(src, &node); err == nil {
			r.ManifestNode = &node
		}
		r.Manifest, r.ManifestErr = manifest.Parse(src)
	}
	r.Undeployed = undeployedFolders(r)
	if b, ok, err := config.LoadBinding(abs); err == nil && ok {
		r.Binding = &b
	}
	if r.IsGit && r.GitOK {
		r.WhiskRemote, r.Fork, r.ForkErr = readRemote(ctx, abs)
	}
	return r, nil
}

func readRemote(ctx context.Context, dir string) (url string, fork *Fork, forkErr string) {
	if out, err := gitOutput(ctx, dir, gitQuick, nil, "remote", "get-url", "whisk"); err == nil {
		url = strings.TrimSpace(string(out))
	} else {
		url = ""
	}
	fork, err := ReadFork(ctx, dir)
	if err != nil {
		return url, nil, err.Error()
	}
	return url, fork, ""
}

func listFiles(ctx context.Context, r Repo) ([]string, map[string]bool, error) {
	tracked := map[string]bool{}
	if r.IsGit && r.GitOK {
		all, err := gitLines(ctx, r.Dir, "ls-files", "-co", "--exclude-standard", "-z")
		if err != nil {
			return nil, nil, err
		}
		t, err := gitLines(ctx, r.Dir, "ls-files", "-z")
		if err != nil {
			return nil, nil, err
		}
		for _, p := range t {
			tracked[p] = true
		}
		return all, tracked, nil
	}
	var ign *gitignore.GitIgnore
	if src, err := os.ReadFile(filepath.Join(r.Dir, ".gitignore")); err == nil {
		ign = gitignore.CompileIgnoreLines(strings.Split(string(src), "\n")...)
	}
	var out []string
	err := filepath.WalkDir(r.Dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(r.Dir, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" || (ign != nil && ign.MatchesPath(rel+"/")) {
				return filepath.SkipDir
			}
			return nil
		}
		if ign != nil && ign.MatchesPath(rel) {
			return nil
		}
		out = append(out, rel)
		tracked[rel] = true
		return nil
	})
	return out, tracked, err
}

func gitLines(ctx context.Context, dir string, args ...string) ([]string, error) {
	raw, err := gitOutput(ctx, dir, gitQuick, nil, args...)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range bytes.Split(raw, []byte{0}) {
		if len(p) > 0 {
			out = append(out, string(p))
		}
	}
	return out, nil
}

const (
	gitQuick   = 2 * time.Minute
	gitHistory = 10 * time.Minute
)

func gitOutput(ctx context.Context, dir string, timeout time.Duration, stdin io.Reader, args ...string) ([]byte, error) {
	cmd := run.Command(ctx, timeout, "git", args...)
	cmd.Dir = dir
	cmd.Stdin = stdin
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return nil, errors.New("git " + strings.Join(args, " ") + ": " + strings.TrimSpace(stderr.String()))
		}
		return nil, err
	}
	return out.Bytes(), nil
}

func isBinary(b []byte) bool {
	head := b
	if len(head) > 8000 {
		head = head[:8000]
	}
	return bytes.IndexByte(head, 0) >= 0
}

func (r Repo) Read(p string) []byte {
	for _, f := range r.Files {
		if f.Path == p {
			return f.Content
		}
	}
	return nil
}

func (r Repo) Has(p string) bool {
	for _, f := range r.Files {
		if f.Path == p {
			return true
		}
	}
	return false
}

func (r Repo) Code(lang stack.Lang) []File {
	var out []File
	for _, f := range r.Files {
		if f.Content == nil || stack.LangOf(f.Path) != lang || stack.IsTest(f.Path) || stack.IsVendored(f.Path) || undeployed(f.Path, r.Undeployed) {
			continue
		}
		out = append(out, f)
	}
	return out
}

func (r Repo) AllCode() []File {
	var out []File
	for _, l := range []stack.Lang{stack.JS, stack.PY, stack.GO} {
		out = append(out, r.Code(l)...)
	}
	return out
}

func lineAt(content []byte, offset int) int {
	if offset > len(content) {
		offset = len(content)
	}
	return bytes.Count(content[:offset], []byte{'\n'}) + 1
}
