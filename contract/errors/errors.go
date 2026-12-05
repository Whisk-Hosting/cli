package errors

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/whisk-run/contract"
)

type Entry struct {
	Code     string   `json:"code"`
	Status   int      `json:"status"`
	Surfaces []string `json:"surfaces"`
	When     string   `json:"when"`
	Fix      string   `json:"fix"`
	Example  string   `json:"example"`
}

type Body struct {
	Error Detail `json:"error"`
}

type Detail struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Fix     string         `json:"fix"`
	Docs    string         `json:"docs"`
	Details map[string]any `json:"details,omitempty"`
}

const DocsBase = "https://skill.whisk.run/errors/"

func New(code, message, fix string, details map[string]any) Body {
	e, _ := Lookup(code)
	if message == "" {
		message = e.When
	}
	if fix == "" {
		fix = e.Fix
	}
	return Body{Error: Detail{Code: code, Message: message, Fix: fix, Docs: DocsBase + code, Details: details}}
}

func (b Body) JSON() []byte {
	out, _ := json.Marshal(b)
	return out
}

var (
	reHeading = regexp.MustCompile(`(?m)^## ([A-Z][A-Z0-9_]+)\s*$`)
	reStatus  = regexp.MustCompile(`(?m)^Status: (\d{3}|-) · Surface: (.+)$`)
	reWhen    = regexp.MustCompile(`(?s)When: (.+?)\n\n`)
	reFix     = regexp.MustCompile(`(?s)Fix: (.+?)\n\n`)
	reExample = regexp.MustCompile("(?s)```json\n(.+?)\n```")
)

type Catalogue struct {
	entries  map[string]Entry
	sections map[string]string
}

func Parse(doc string) Catalogue {
	out := Catalogue{entries: map[string]Entry{}, sections: map[string]string{}}
	locs := reHeading.FindAllStringSubmatchIndex(doc, -1)
	for i, loc := range locs {
		end := len(doc)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		section := doc[loc[1]:end]
		e := Entry{Code: doc[loc[2]:loc[3]]}
		if m := reStatus.FindStringSubmatch(section); m != nil {
			e.Status, _ = strconv.Atoi(m[1])
			for _, s := range strings.Split(m[2], ",") {
				e.Surfaces = append(e.Surfaces, strings.TrimSpace(s))
			}
		}
		if m := reWhen.FindStringSubmatch(section); m != nil {
			e.When = oneLine(m[1])
		}
		if m := reFix.FindStringSubmatch(section); m != nil {
			e.Fix = oneLine(m[1])
		}
		if m := reExample.FindStringSubmatch(section); m != nil {
			e.Example = m[1]
		}
		out.entries[e.Code] = e
		if _, seen := out.sections[e.Code]; !seen {
			out.sections[e.Code] = strings.TrimSpace(doc[loc[0]:end])
		}
	}
	return out
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func (c Catalogue) Lookup(code string) (Entry, bool) {
	e, ok := c.entries[code]
	return e, ok
}

func (c Catalogue) Codes() []string {
	out := make([]string, 0, len(c.entries))
	for code := range c.entries {
		out = append(out, code)
	}
	sort.Strings(out)
	return out
}

func (c Catalogue) Section(code string) (string, bool) {
	s, ok := c.sections[code]
	return s, ok
}

var public = Parse(contract.ErrorsDoc)

func Lookup(code string) (Entry, bool) { return public.Lookup(code) }

func Codes() []string { return public.Codes() }

func Section(code string) (string, bool) { return public.Section(code) }
