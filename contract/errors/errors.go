package errors

import (
	"cmp"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/whisk-run/contract"
)

type Entry struct {
	Code     string   `json:"code"`
	Status   int      `json:"status"`
	Surfaces []string `json:"surfaces"`
	When     string   `json:"when"`
	Message  string   `json:"message"`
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
	return Body{Error: Detail{Code: code, Message: cmp.Or(message, e.Message), Fix: cmp.Or(fix, e.Fix), Docs: DocsBase + code, Details: details}}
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

type parsed struct {
	entry   Entry
	section string
}

func Parse(doc string) Catalogue {
	locs := reHeading.FindAllStringSubmatchIndex(doc, -1)
	all := slices.Collect(func(yield func(parsed) bool) {
		for i, loc := range locs {
			end := sectionEnd(locs, i, len(doc))
			if !yield(parsed{entry: entryOf(doc[loc[2]:loc[3]], doc[loc[1]:end]), section: strings.TrimSpace(doc[loc[0]:end])}) {
				return
			}
		}
	})
	return Catalogue{
		entries: maps.Collect(func(yield func(string, Entry) bool) {
			for _, p := range all {
				if !yield(p.entry.Code, p.entry) {
					return
				}
			}
		}),
		sections: maps.Collect(func(yield func(string, string) bool) {
			for _, p := range slices.Backward(all) {
				if !yield(p.entry.Code, p.section) {
					return
				}
			}
		}),
	}
}

func sectionEnd(locs [][]int, i, docEnd int) int {
	if i+1 < len(locs) {
		return locs[i+1][0]
	}
	return docEnd
}

func entryOf(code, section string) Entry {
	status, surfaces := statusOf(section)
	example := firstGroup(reExample, section)
	return Entry{Code: code, Status: status, Surfaces: surfaces, When: oneLine(firstGroup(reWhen, section)),
		Message: exampleMessage(example), Fix: oneLine(firstGroup(reFix, section)), Example: example}
}

func exampleMessage(example string) string {
	var b Body
	if json.Unmarshal([]byte(example), &b) != nil {
		return ""
	}
	return b.Error.Message
}

func statusOf(section string) (int, []string) {
	m := reStatus.FindStringSubmatch(section)
	if m == nil {
		return 0, nil
	}
	status, _ := strconv.Atoi(m[1])
	return status, slices.Collect(func(yield func(string) bool) {
		for _, s := range strings.Split(m[2], ",") {
			if !yield(strings.TrimSpace(s)) {
				return
			}
		}
	})
}

func firstGroup(re *regexp.Regexp, section string) string {
	m := re.FindStringSubmatch(section)
	if m == nil {
		return ""
	}
	return m[1]
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func (c Catalogue) Lookup(code string) (Entry, bool) {
	e, ok := c.entries[code]
	return e, ok
}

func (c Catalogue) Codes() []string {
	return slices.AppendSeq(make([]string, 0, len(c.entries)), slices.Values(slices.Sorted(maps.Keys(c.entries))))
}

func (c Catalogue) Section(code string) (string, bool) {
	s, ok := c.sections[code]
	return s, ok
}

var public = Parse(contract.ErrorsDoc)

func Lookup(code string) (Entry, bool) { return public.Lookup(code) }

func Codes() []string { return public.Codes() }

func Section(code string) (string, bool) { return public.Section(code) }
