package safefile

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
)

type step struct {
	path string
	mode fs.FileMode
	err  error
}

func cleanRel(root, rel string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." || filepath.IsAbs(clean) || filepath.VolumeName(clean) != "" || strings.HasPrefix(clean, string(filepath.Separator)) ||
		clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("refusing to write %s: the path is outside %s", rel, root)
	}
	return clean, nil
}

func mapped[T, U any](xs []T, f func(int, T) U) []U {
	return slices.Collect(func(yield func(U) bool) {
		for i, x := range xs {
			if !yield(f(i, x)) {
				return
			}
		}
	})
}

func walk(root, clean string) []string {
	parts := strings.Split(clean, string(filepath.Separator))
	return mapped(parts, func(i int, _ string) string {
		return filepath.Join(root, filepath.Join(parts[:i+1]...))
	})
}

func existing(steps []step) []step {
	gone := slices.IndexFunc(steps, func(s step) bool { return errors.Is(s.err, fs.ErrNotExist) })
	if gone < 0 {
		return steps
	}
	return steps[:gone]
}

func judge(root, rel, clean string, steps []step) (string, error) {
	seen := existing(steps)
	if failed := slices.IndexFunc(seen, func(s step) bool { return s.err != nil }); failed >= 0 {
		return "", seen[failed].err
	}
	if link := slices.IndexFunc(seen, func(s step) bool { return s.mode&fs.ModeSymlink != 0 }); link >= 0 {
		return "", fmt.Errorf("refusing to write %s: %s is a symbolic link", rel, seen[link].path)
	}
	return filepath.Join(root, clean), nil
}

func firstErr(errs ...error) error {
	at := slices.IndexFunc(errs, func(err error) bool { return err != nil })
	if at < 0 {
		return nil
	}
	return errs[at]
}
