//purity:shell

package safefile

import (
	"io/fs"
	"os"
	"path/filepath"
)

func Inside(root, rel string) (string, error) {
	clean, err := cleanRel(root, rel)
	if err != nil {
		return "", err
	}
	return judge(root, rel, clean, mapped(walk(root, clean), func(_ int, path string) step {
		return lstat(path)
	}))
}

func lstat(path string) step {
	info, err := os.Lstat(path)
	if err != nil {
		return step{path: path, err: err}
	}
	return step{path: path, mode: info.Mode()}
}

func Write(root, rel string, data []byte, perm fs.FileMode) error {
	target, err := Inside(root, rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return WriteFile(target, data, perm)
}

func WriteFile(path string, data []byte, perm fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := fill(tmp, data); err != nil {
		return err
	}
	if err := os.Chmod(name, perm); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func fill(tmp *os.File, data []byte) error {
	_, werr := tmp.Write(data)
	serr := tmp.Sync()
	cerr := tmp.Close()
	return firstErr(werr, serr, cerr)
}
