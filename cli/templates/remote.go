package templates

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

var Remote = map[string]string{"shop": "shop", "site": "site"}

const RemoteBase = "https://github.com/whisk-hosting"

const (
	maxArchive = 64 << 20
	maxFile    = 16 << 20
	maxFiles   = 5000
)

var released = regexp.MustCompile(`^\d{4}\.\d{2}\.\d{2}-[0-9a-f]{7,40}$`)

func ArchiveURL(base, repo, version string) string {
	ref := "refs/heads/main"
	if released.MatchString(version) {
		ref = "refs/tags/" + version
	}
	return strings.TrimRight(base, "/") + "/" + repo + "/archive/" + ref + ".tar.gz"
}

func FromArchive(r io.Reader) (map[string]File, error) {
	zr, err := gzip.NewReader(io.LimitReader(r, maxArchive+1))
	if err != nil {
		return nil, fmt.Errorf("the template is not a gzip archive: %w", err)
	}
	tr := tar.NewReader(zr)
	out := map[string]File{}
	var top string
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("the template archive is damaged: %w", err)
		}
		name := strings.TrimPrefix(h.Name, "./")
		first, rest, _ := strings.Cut(name, "/")
		if top == "" {
			top = first
		}
		if first != top {
			return nil, fmt.Errorf("the template archive holds %s outside its folder", h.Name)
		}
		switch h.Typeflag {
		case tar.TypeDir, tar.TypeXGlobalHeader:
			continue
		case tar.TypeReg:
		default:
			return nil, fmt.Errorf("the template archive holds %s, which is not a plain file", h.Name)
		}
		clean := path.Clean(rest)
		if rest == "" || clean != rest || path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
			return nil, fmt.Errorf("the template archive holds a path that will not do: %s", h.Name)
		}
		if h.Size > maxFile {
			return nil, fmt.Errorf("the template's %s is larger than %d MB", clean, maxFile>>20)
		}
		if len(out) >= maxFiles {
			return nil, fmt.Errorf("the template holds more than %d files", maxFiles)
		}
		body, err := io.ReadAll(io.LimitReader(tr, maxFile))
		if err != nil {
			return nil, fmt.Errorf("the template archive is damaged: %w", err)
		}
		mode := fs.FileMode(0o644)
		if h.Mode&0o111 != 0 {
			mode = 0o755
		}
		out[clean] = File{Mode: mode, Content: string(body)}
	}
	if len(out) == 0 {
		return nil, errors.New("the template archive is empty")
	}
	if _, ok := out["whisk.yaml"]; !ok {
		return nil, errors.New("the template has no whisk.yaml")
	}
	return out, nil
}
