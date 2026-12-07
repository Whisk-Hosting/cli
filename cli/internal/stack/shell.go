//purity:shell

package stack

import (
	"bytes"

	"github.com/pelletier/go-toml/v2"
	"golang.org/x/mod/modfile"
)

type pyproject struct {
	Project struct {
		Dependencies         []string            `toml:"dependencies"`
		OptionalDependencies map[string][]string `toml:"optional-dependencies"`
	} `toml:"project"`
	DependencyGroups map[string][]any `toml:"dependency-groups"`
	Tool             struct {
		Poetry struct {
			Dependencies map[string]any `toml:"dependencies"`
		} `toml:"poetry"`
	} `toml:"tool"`
}

func Detect(files []string, read func(string) []byte) Stack {
	requires, err := goRequires(bytes.Clone(read("go.mod")))
	return detect(files, sources{packageJSON: read("package.json"), pyproject: pyprojectOf(read("pyproject.toml")),
		requirements: read("requirements.txt"), requires: requires, gomodErr: err})
}

func pyprojectOf(text []byte) pyproject {
	var doc pyproject
	if err := toml.Unmarshal(text, &doc); err != nil {
		return pyproject{}
	}
	return doc
}

func goRequires(gomod []byte) ([]*modfile.Require, error) {
	f, err := modfile.ParseLax("go.mod", gomod, nil)
	if err != nil {
		return nil, err
	}
	return f.Require, nil
}
