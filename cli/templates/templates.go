package templates

//go:generate go run ./gen

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/whisk-run/cli/internal/safefile"
	"github.com/whisk-run/cli/scaffold"
)

type File struct {
	Mode    os.FileMode
	Content string
}

var files = &fileSet{byName: map[string]map[string]File{}}

type fileSet struct {
	mu     sync.Mutex
	byName map[string]map[string]File
}

func (s *fileSet) add(name string, set map[string]File) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.byName[name] == nil {
		s.byName[name] = map[string]File{}
	}
	maps.Copy(s.byName[name], set)
}

func (s *fileSet) get(name string) (map[string]File, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.byName[name]
	return f, ok
}

func (s *fileSet) names() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Collect(maps.Keys(s.byName))
}

func add(name string, set map[string]File) { files.add(name, set) }

var Names = map[string]string{"ts": "typescript", "typescript": "typescript", "py": "python", "python": "python", "go": "go", "next": "next", "nextjs": "next", "astro": "astro", "shop": "shop", "site": "site", "website": "site"}

func Files(name string) (map[string]File, bool) {
	folder, ok := Names[name]
	if !ok {
		return nil, false
	}
	return files.get(folder)
}

func List() []string {
	out := files.names()
	for k := range Remote {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func Write(dir, name, slug string) ([]string, error) {
	tf, ok := Files(name)
	if !ok {
		return nil, fmt.Errorf("unknown template %q; use ts, py, go, next, astro, shop or site", name)
	}
	return WriteFiles(dir, tf, slug)
}

func WriteFiles(dir string, tf map[string]File, slug string) ([]string, error) {
	paths := make([]string, 0, len(tf))
	for p := range tf {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		target, err := safefile.Inside(dir, p)
		if err != nil {
			return nil, err
		}
		if _, err := os.Lstat(target); err == nil {
			return nil, fmt.Errorf("%s exists; a template is only written into an empty directory", p)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	for _, p := range paths {
		f := tf[p]
		content := f.Content
		if p == "whisk.yaml" {
			content = RenameManifest(content, slug)
		}
		if err := safefile.Write(dir, p, []byte(content), f.Mode.Perm()); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

func RenameManifest(src, slug string) string {
	lines := strings.Split(src, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "name:") {
			lines[i] = "name: " + scaffold.ManifestName(slug)
			break
		}
	}
	return strings.Join(lines, "\n")
}
