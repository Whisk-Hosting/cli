package graph

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"gopkg.in/yaml.v3"

	"github.com/whisk-run/contract"
)

const End = "end"

type Graph struct {
	Steps []Step `json:"steps"`
}

type StepKind string

const (
	KindRun      StepKind = "run"
	KindApproval StepKind = "approval"
	KindSleep    StepKind = "sleep"
	KindWait     StepKind = "wait"
)

type Step struct {
	ID       string            `json:"id"`
	Kind     StepKind          `json:"kind,omitempty"`
	Next     string            `json:"next,omitempty"`
	Branches map[string]string `json:"branches,omitempty"`
	Label    string            `json:"label,omitempty"`
}

func (s Step) IsDecision() bool { return strings.HasSuffix(s.ID, "?") }

type Problem struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

func (p Problem) String() string { return p.Path + ": " + p.Message }

type Problems []Problem

func (ps Problems) Error() string {
	parts := slices.Collect(func(yield func(string) bool) {
		for _, p := range ps {
			if !yield(p.String()) {
				return
			}
		}
	})
	return fmt.Sprintf("graph has %d problem(s): %s", len(ps), strings.Join(parts, "; "))
}

var compiled = func() *jsonschema.Schema {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(contract.GraphSchema))
	if err != nil {
		panic("graph.schema.json: " + err.Error())
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource("graph.schema.json", doc); err != nil {
		panic("graph.schema.json: " + err.Error())
	}
	s, err := c.Compile("graph.schema.json")
	if err != nil {
		panic("graph.schema.json: " + err.Error())
	}
	return s
}()

var printer = message.NewPrinter(language.English)

func Parse(src []byte) (Graph, error) {
	var raw any
	if err := yaml.Unmarshal(src, &raw); err != nil {
		return Graph{}, Problems{{Path: "", Message: "does not parse as YAML: " + err.Error()}}
	}
	if raw == nil {
		return Graph{}, Problems{{Path: "", Message: "the file is empty"}}
	}
	if err := compiled.Validate(raw); err != nil {
		var ve *jsonschema.ValidationError
		if ok := errors.As(err, &ve); ok {
			return Graph{}, flatten(ve)
		}
		return Graph{}, Problems{{Path: "", Message: err.Error()}}
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return Graph{}, Problems{{Path: "", Message: err.Error()}}
	}
	var g Graph
	if err := json.Unmarshal(b, &g); err != nil {
		return Graph{}, Problems{{Path: "", Message: err.Error()}}
	}
	for i := range g.Steps {
		if g.Steps[i].Kind == "" {
			g.Steps[i].Kind = KindRun
		}
	}
	if ps := rules(g); ps != nil {
		return Graph{}, ps
	}
	return g, nil
}

func flatten(ve *jsonschema.ValidationError) Problems {
	var out Problems
	var walk func(e *jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		if len(e.Causes) > 0 {
			for _, c := range e.Causes {
				walk(c)
			}
			return
		}
		out = append(out, Problem{Path: "/" + strings.Join(e.InstanceLocation, "/"), Message: e.ErrorKind.LocalizedString(printer)})
	}
	walk(ve)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func rules(g Graph) Problems {
	firstAt := func(id string) int { return slices.IndexFunc(g.Steps, func(s Step) bool { return s.ID == id }) }
	index := maps.Collect(func(yield func(string, int) bool) {
		for i, s := range g.Steps {
			if firstAt(s.ID) == i && !yield(s.ID, i) {
				return
			}
		}
	})
	resolves := func(target string) bool {
		_, ok := index[target]
		return ok || target == End
	}
	dups := duplicates(g.Steps, index)
	links := danglingLinks(g.Steps, resolves)
	if ps := slices.Concat(dups, links); len(ps) > 0 {
		return ps
	}
	lost := slices.Collect(func(yield func(Problem) bool) {
		for _, id := range unreachable(g) {
			if !yield(Problem{Path: fmt.Sprintf("/steps/%d", index[id]), Message: id + " is not reachable from the first step"}) {
				return
			}
		}
	})
	if len(lost) == 0 {
		return nil
	}
	return lost
}

func (g Graph) Successors(i int) []string {
	return filter(g.successors(i), func(id string) bool { return id != End })
}

func (g Graph) successors(i int) []string {
	s := g.Steps[i]
	switch {
	case s.IsDecision():
		return each(sortedLabels(s.Branches), func(l string) string { return s.Branches[l] })
	case s.Next != "":
		return []string{s.Next}
	case i+1 < len(g.Steps):
		return []string{g.Steps[i+1].ID}
	}
	return nil
}

func unreachable(g Graph) []string {
	if len(g.Steps) == 0 {
		return nil
	}
	index := maps.Collect(func(yield func(string, int) bool) {
		for i, s := range g.Steps {
			if !yield(s.ID, i) {
				return
			}
		}
	})
	seen := reach(g, index, nil, []string{g.Steps[0].ID})
	return filter(stepIDs(g.Steps, func(Step) bool { return true }), func(id string) bool { return !slices.Contains(seen, id) })
}

func reach(g Graph, index map[string]int, seen, frontier []string) []string {
	if len(frontier) == 0 {
		return seen
	}
	now := slices.Concat(seen, frontier)
	next := slices.Collect(func(yield func(string) bool) {
		for _, id := range frontier {
			for _, succ := range g.Successors(index[id]) {
				if !yield(succ) {
					return
				}
			}
		}
	})
	return reach(g, index, now, filter(unique(next), func(id string) bool { return !slices.Contains(now, id) }))
}

func (g Graph) StepIDs() []string {
	return stepIDs(g.Steps, func(s Step) bool { return !s.IsDecision() })
}

func stepIDs(steps []Step, keep func(Step) bool) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, s := range steps {
			if keep(s) && !yield(s.ID) {
				return
			}
		}
	})
}

func (g Graph) Drift(observed []string) ([]string, []string) {
	ids := g.StepIDs()
	names := each(observed, func(name string) string { return strings.TrimSuffix(name, "/request") })
	unexpected := filter(unique(names), func(name string) bool { return !slices.Contains(ids, name) })
	neverRan := filter(ids, func(id string) bool { return !slices.Contains(names, id) })
	return unexpected, neverRan
}

func sortedLabels(m map[string]string) []string {
	return slices.Sorted(maps.Keys(m))
}

func each(in []string, f func(string) string) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, s := range in {
			if !yield(f(s)) {
				return
			}
		}
	})
}

func unique(in []string) []string {
	return slices.Collect(func(yield func(string) bool) {
		for i, s := range in {
			if slices.Index(in, s) == i && !yield(s) {
				return
			}
		}
	})
}

func filter(in []string, keep func(string) bool) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, s := range in {
			if keep(s) && !yield(s) {
				return
			}
		}
	})
}

func duplicates(steps []Step, index map[string]int) []Problem {
	return slices.Collect(func(yield func(Problem) bool) {
		for i, s := range steps {
			if j := index[s.ID]; j != i && !yield(Problem{Path: fmt.Sprintf("/steps/%d/id", i), Message: fmt.Sprintf("duplicate step id %s (also /steps/%d)", s.ID, j)}) {
				return
			}
		}
	})
}

func danglingLinks(steps []Step, resolves func(string) bool) []Problem {
	return slices.Collect(func(yield func(Problem) bool) {
		for i, s := range steps {
			if s.Next != "" && !resolves(s.Next) && !yield(Problem{Path: fmt.Sprintf("/steps/%d/next", i), Message: s.Next + " is not a step in this graph"}) {
				return
			}
			for _, label := range sortedLabels(s.Branches) {
				if t := s.Branches[label]; !resolves(t) && !yield(Problem{Path: fmt.Sprintf("/steps/%d/branches/%s", i, label), Message: t + " is not a step in this graph"}) {
					return
				}
			}
			if s.IsDecision() && s.Kind != KindRun && !yield(Problem{Path: fmt.Sprintf("/steps/%d/kind", i), Message: "a decision node has no kind"}) {
				return
			}
		}
	})
}
