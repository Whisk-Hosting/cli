package custom

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

const ChangesDir = "custom/changes"

const (
	AskedMax  = 1000
	ListMax   = 200
	RecordMax = 64 << 10
	pathMax   = 512
)

type Change struct {
	Name    string   `json:"name"`
	Asked   string   `json:"asked"`
	Touches []string `json:"touches"`
	Checks  []string `json:"checks"`
}

type Problem struct {
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
}

var changeName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

func ChangeName(name string) bool { return changeName.MatchString(name) }

func RecordPath(name string) string { return ChangesDir + "/" + name + ".yaml" }

func RecordName(p string) (string, bool) {
	dir, file := path.Split(p)
	name, ok := strings.CutSuffix(file, ".yaml")
	return name, ok && dir == ChangesDir+"/" && ChangeName(name)
}

func InChanges(p string) bool { return strings.HasPrefix(p, ChangesDir+"/") }

func Exempt(p string) bool { return InChanges(p) || strings.HasPrefix(p, ".whisk/") }

func WhiskSQL(p string) bool {
	return strings.HasSuffix(strings.ToLower(p), ".sql") && !strings.HasPrefix(p, "custom/")
}

func ParseChange(name string, src []byte) (Change, []Problem) {
	c := Change{Name: name}
	switch {
	case len(src) > RecordMax:
		return c, []Problem{{Message: fmt.Sprintf("is over %d KiB, and a record says what was asked in a few sentences", RecordMax>>10)}}
	case !utf8.Valid(src) || slices.Contains(src, 0):
		return c, []Problem{{Message: "is not UTF-8 text"}}
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		line, text := yamlError(err)
		return c, []Problem{{Line: line, Message: "does not parse as YAML: " + text}}
	}
	if len(doc.Content) == 0 {
		return c, []Problem{{Message: "is empty: write what was asked in asked, the files in touches and the tests in checks"}}
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return c, []Problem{{Line: root.Line, Message: "is not a mapping of asked, touches and checks"}}
	}
	var out []Problem
	seen := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i], root.Content[i+1]
		if seen[k.Value] {
			out = append(out, Problem{k.Line, k.Value + " is there twice"})
			continue
		}
		seen[k.Value] = true
		var ps []Problem
		switch k.Value {
		case "asked":
			c.Asked, ps = asked(k, v)
		case "touches":
			c.Touches, ps = paths("touches", k, v, true)
		case "checks":
			c.Checks, ps = paths("checks", k, v, false)
		default:
			ps = []Problem{{k.Line, fmt.Sprintf("has %s, which a record does not take: it takes asked, touches and checks", k.Value)}}
		}
		out = append(out, ps...)
	}
	for _, missing := range []struct{ key, why string }{
		{"asked", "says nothing in asked: write what the business asked for, in its own plain words"},
		{"touches", "names nothing in touches: name each file the change adds, changes or deletes"},
		{"checks", "names nothing in checks: name the tests that prove the change works"},
	} {
		if !seen[missing.key] {
			out = append(out, Problem{Message: missing.why})
		}
	}
	return c, out
}

func asked(k, v *yaml.Node) (string, []Problem) {
	if v.Kind != yaml.ScalarNode {
		return "", []Problem{{v.Line, "asked is not text: write what the business asked for, in its own plain words"}}
	}
	text := strings.TrimSpace(v.Value)
	switch {
	case text == "" || v.Tag == "!!null":
		return "", []Problem{{k.Line, "says nothing in asked: write what the business asked for, in its own plain words"}}
	case utf8.RuneCountInString(text) > AskedMax:
		return text, []Problem{{v.Line, fmt.Sprintf("asked is over %d characters: say what was asked in a few sentences", AskedMax)}}
	}
	return text, nil
}

func paths(key string, k, v *yaml.Node, folder bool) ([]string, []Problem) {
	if v.Kind != yaml.SequenceNode {
		if v.Kind == yaml.ScalarNode && v.Tag == "!!null" {
			return nil, []Problem{{k.Line, emptyList(key)}}
		}
		return nil, []Problem{{v.Line, key + " is not a list: write each path on a line of its own starting -"}}
	}
	if len(v.Content) == 0 {
		return nil, []Problem{{k.Line, emptyList(key)}}
	}
	if len(v.Content) > ListMax {
		return nil, []Problem{{k.Line, fmt.Sprintf("%s names over %d paths: name a folder ending / for everything in it", key, ListMax)}}
	}
	var out []string
	var ps []Problem
	for _, item := range v.Content {
		if item.Kind != yaml.ScalarNode {
			ps = append(ps, Problem{item.Line, key + " has an entry that is not a path"})
			continue
		}
		p := strings.TrimSpace(item.Value)
		if why := PathProblem(p, folder); why != "" {
			ps = append(ps, Problem{item.Line, fmt.Sprintf("%s has %s, which %s", key, strconv.Quote(p), why)})
			continue
		}
		out = append(out, p)
	}
	return out, ps
}

func emptyList(key string) string {
	if key == "checks" {
		return "names nothing in checks: name the tests that prove the change works"
	}
	return "names nothing in touches: name each file the change adds, changes or deletes"
}

func PathProblem(p string, folder bool) string {
	file := strings.TrimSuffix(p, "/")
	switch {
	case p == "":
		return "is empty"
	case len(p) > pathMax:
		return fmt.Sprintf("is over %d characters", pathMax)
	case strings.ContainsAny(p, "*?[]{}"):
		if folder {
			return "is a pattern: name each file, or a folder ending / for everything in it"
		}
		return "is a pattern: name each test file"
	case strings.ContainsFunc(p, func(r rune) bool { return r == '\\' || unicode.IsControl(r) }):
		return "is not a path from the code's root: write it with / between folders"
	case !folder && file != p:
		return "is a folder: name each test file"
	case file == "" || path.IsAbs(file) || path.Clean(file) != file || file == "." || file == ".." || strings.HasPrefix(file, "../"):
		return "is not a path from the code's root, such as custom/server/warehouse.ts"
	case InChanges(p) || file == ChangesDir:
		return "is where the records are kept, which are never a change"
	}
	return ""
}

func Covers(touch, p string) bool {
	return touch == p || strings.HasSuffix(touch, "/") && strings.HasPrefix(p, touch)
}

func Uncovered(changed []string, changes []Change) []string {
	return slices.Sorted(maps.Keys(maps.Collect(func(yield func(string, bool) bool) {
		for _, p := range changed {
			if !Exempt(p) && !slices.ContainsFunc(changes, func(c Change) bool { return names(c, p) }) && !yield(p, true) {
				return
			}
		}
	})))
}

func Unchanged(changed []string, c Change) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, t := range c.Touches {
			if !slices.ContainsFunc(changed, func(p string) bool { return !Exempt(p) && Covers(t, p) }) && !yield(t) {
				return
			}
		}
	})
}

func names(c Change, p string) bool {
	return slices.ContainsFunc(c.Touches, func(t string) bool { return Covers(t, p) })
}

func Records(files map[string][]byte) ([]Change, map[string][]Problem) {
	var out []Change
	problems := map[string][]Problem{}
	for p, src := range files {
		name, ok := RecordName(p)
		if !ok {
			problems[p] = []Problem{{Message: "is not a record: custom/changes holds one file a change, named for it in lower-case letters, digits and dashes and ending .yaml"}}
			continue
		}
		c, ps := ParseChange(name, src)
		if len(ps) > 0 {
			problems[p] = ps
			continue
		}
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b Change) int { return strings.Compare(a.Name, b.Name) })
	return out, problems
}

var yamlLine = regexp.MustCompile(`^yaml: line (\d+): `)

func yamlError(err error) (int, string) {
	text := err.Error()
	if m := yamlLine.FindStringSubmatch(text); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n, strings.TrimPrefix(text, m[0])
	}
	return 0, strings.TrimPrefix(text, "yaml: ")
}
