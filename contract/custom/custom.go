//whisk:pure

package custom

import (
	"fmt"
	"path"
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
	dir, name := path.Split(p)
	dir = strings.TrimSuffix(dir, "/")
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
	total := 0
	for _, folder := range []struct {
		dir   string
		files []File
	}{{MigrationsDir, migrations}, {ViewsDir, views}} {
		seen := map[string]bool{}
		for _, f := range folder.files {
			switch {
			case !FileName(f.Name):
				return fmt.Sprintf("%s/%q is not a name Whisk runs: use letters, digits, _, - and . and end it .sql", folder.dir, f.Name)
			case seen[f.Name]:
				return fmt.Sprintf("%s/%s is there twice", folder.dir, f.Name)
			case len(f.SQL) > FileMax:
				return fmt.Sprintf("%s/%s is over %d KiB", folder.dir, f.Name, FileMax>>10)
			case !utf8.ValidString(f.SQL) || strings.ContainsRune(f.SQL, 0):
				return fmt.Sprintf("%s/%s is not UTF-8 text", folder.dir, f.Name)
			}
			seen[f.Name] = true
			total += len(f.SQL)
		}
	}
	if total > TotalMax {
		return fmt.Sprintf("the files of %s and %s are over %d MiB together", MigrationsDir, ViewsDir, TotalMax>>20)
	}
	return ""
}
