package custom

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	MigrationsDir = "custom/migrations"
	ViewsDir      = "custom/views"
	FileMax       = 256 << 10
	TotalMax      = 2 << 20
	nameMax       = 128
)

type File struct {
	Name string
	SQL  string
}

func Runs(p string) bool {
	parent, name := path.Split(p)
	dir := strings.TrimSuffix(parent, "/")
	return (dir == MigrationsDir || dir == ViewsDir) && strings.HasSuffix(name, ".sql")
}

func FileName(name string) bool {
	base, ok := strings.CutSuffix(name, ".sql")
	if !ok || base == "" || len(name) > nameMax || base[0] == '.' || base[0] == '-' {
		return false
	}
	return !strings.ContainsFunc(base, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.')
	})
}

func Check(migrations, views []File) string {
	if problem := cmp.Or(folderProblem(MigrationsDir, migrations), folderProblem(ViewsDir, views)); problem != "" {
		return problem
	}
	if sqlSize(migrations)+sqlSize(views) > TotalMax {
		return fmt.Sprintf("the files of %s and %s are over %d MiB together", MigrationsDir, ViewsDir, TotalMax>>20)
	}
	return ""
}

func folderProblem(dir string, files []File) string {
	for i, f := range files {
		if problem := fileProblem(dir, f, files[:i]); problem != "" {
			return problem
		}
	}
	return ""
}

func fileProblem(dir string, f File, before []File) string {
	switch {
	case !FileName(f.Name):
		return fmt.Sprintf("%s/%q is not a name Whisk runs: use letters, digits, _, - and . and end it .sql", dir, f.Name)
	case slices.ContainsFunc(before, func(b File) bool { return b.Name == f.Name }):
		return fmt.Sprintf("%s/%s is there twice", dir, f.Name)
	case len(f.SQL) > FileMax:
		return fmt.Sprintf("%s/%s is over %d KiB", dir, f.Name, FileMax>>10)
	case !utf8.ValidString(f.SQL) || strings.ContainsRune(f.SQL, 0):
		return fmt.Sprintf("%s/%s is not UTF-8 text", dir, f.Name)
	}
	return ""
}

func sqlSize(files []File) int {
	if len(files) == 0 {
		return 0
	}
	return len(files[0].SQL) + sqlSize(files[1:])
}
