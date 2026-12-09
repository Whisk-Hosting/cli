package note

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxTitle    = 72
	MaxChanges  = 12
	MaxChange   = 160
	Code        = "CHANGE_NOTE_INVALID"
	Fix         = "Give the change a title of at most 72 characters that says what people will notice, such as \"Invoices can be paid by card\". Put each thing that changed on a line of its own under it, at most 12 lines of 160 characters, in the words of the people who use the app."
	bulletMarks = "-*•"
	joiningEnds = ",;:(/&–-"
)

type Note struct {
	Title   string   `json:"title"`
	Changes []string `json:"changes"`
}

var (
	trailerLine   = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9]*-[A-Za-z0-9-]+|(?i:release|fixes|closes|refs)): \S`)
	sentenceBreak = regexp.MustCompile(`([.!?])\s+([A-Z0-9"“])`)
	joiningWords  = []string{"a", "an", "the", "and", "or", "but", "of", "to", "in", "on", "for", "with", "from", "by", "at", "as", "is", "are", "was", "were", "that", "its", "their", "when", "than"}
)

func Read(message string) Note {
	lines := strings.Split(strings.ReplaceAll(message, "\r\n", "\n"), "\n")
	start := slices.IndexFunc(lines, filled)
	if start < 0 {
		return Note{Changes: []string{}}
	}
	return Note{Title: oneLine(lines[start]), Changes: changeLines(withoutTrailers(lines[start+1:]))}
}

func Of(message string) Note {
	return Fit(Read(message))
}

func Problems(n Note) []string {
	title := utf8.RuneCountInString(strings.TrimSpace(n.Title))
	return append([]string{}, slices.Concat(titleProblems(n.Title, title), countProblems(len(n.Changes)), lineProblems(n.Changes))...)
}

func titleProblems(raw string, title int) []string {
	switch {
	case title == 0:
		return []string{"The change has no title."}
	case strings.ContainsAny(raw, "\r\n"):
		return []string{"The change's title is more than one line."}
	case title > MaxTitle:
		return []string{fmt.Sprintf("The change's title is %d characters, and a title is at most %d.", title, MaxTitle)}
	}
	return []string{}
}

func countProblems(n int) []string {
	if n > MaxChanges {
		return []string{fmt.Sprintf("The change has %d lines under its title, and it takes at most %d.", n, MaxChanges)}
	}
	return []string{}
}

func lineProblems(changes []string) []string {
	out := []string{}
	for i, c := range changes {
		n := utf8.RuneCountInString(strings.TrimSpace(c))
		switch {
		case n == 0:
			out = append(out, fmt.Sprintf("Line %d under the title is empty.", i+1))
		case strings.ContainsAny(c, "\r\n"):
			out = append(out, fmt.Sprintf("Line %d under the title is more than one line.", i+1))
		case n > MaxChange:
			out = append(out, fmt.Sprintf("Line %d under the title is %d characters, and a line is at most %d.", i+1, n, MaxChange))
		}
	}
	return out
}

func Fit(n Note) Note {
	title, moved := fitTitle(oneLine(n.Title))
	changes := slices.Concat(moved, n.Changes)
	fitted := make([]string, 0, len(changes))
	for _, c := range changes {
		if line := clip(oneLine(c), MaxChange); line != "" {
			fitted = append(fitted, line)
		}
	}
	return Note{Title: title, Changes: fitted[:min(len(fitted), MaxChanges)]}
}

func Fits(n Note) bool {
	return len(Problems(n)) == 0
}

func Message(n Note) string {
	if len(n.Changes) == 0 {
		return n.Title
	}
	lines := make([]string, len(n.Changes))
	for i, c := range n.Changes {
		lines[i] = "- " + c
	}
	return n.Title + "\n\n" + strings.Join(lines, "\n")
}

func Advice(message, called string) string {
	read := Read(message)
	fitted := Fit(read)
	switch {
	case read.Title == "":
		return ""
	case fitted.Title != read.Title:
		return fmt.Sprintf("%s's title is %d characters, so Whisk shows %q as its title and moved the rest under What changed (%s). %s", called, utf8.RuneCountInString(read.Title), fitted.Title, Code, Fix)
	case len(read.Changes) == 0:
		return fmt.Sprintf("%s has a title and no lines under it, so the business reads only %q for this change. Write the title, a blank line, then one plain line for each thing people will see or can now do.", called, read.Title)
	}
	return ""
}

func fitTitle(title string) (string, []string) {
	if utf8.RuneCountInString(title) <= MaxTitle {
		return title, []string{}
	}
	sentences := sentencesOf(title)
	first, rest := sentences[0], sentences[1:]
	if n := utf8.RuneCountInString(first); n <= MaxTitle && n > 0 {
		return strings.TrimSuffix(first, "."), rest
	}
	if head, tail, ok := strings.Cut(first, ": "); ok && utf8.RuneCountInString(head) <= MaxTitle && len(strings.Fields(head)) > 0 {
		return head, slices.Concat([]string{capital(tail)}, rest)
	}
	return clip(first, MaxTitle), sentences
}

func capital(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

func clip(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	cut := string(r[:limit-1])
	if i := strings.LastIndexByte(cut, ' '); i > len(cut)/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:-–") + "…"
}

func filled(line string) bool {
	return strings.TrimSpace(line) != ""
}

func lastFilled(lines []string) int {
	for i := len(lines) - 1; i >= 0; i-- {
		if filled(lines[i]) {
			return i
		}
	}
	return -1
}

func lastBlankBefore(lines []string, end int) int {
	for i := end - 1; i >= 0; i-- {
		if !filled(lines[i]) {
			return i
		}
	}
	return -1
}

func withoutTrailers(body []string) []string {
	end := lastFilled(body) + 1
	start := lastBlankBefore(body, end) + 1
	if start < end && !slices.ContainsFunc(body[start:end], func(l string) bool { return !trailer(l) }) {
		return body[:start]
	}
	return body[:end]
}

func trailer(line string) bool {
	return trailerLine.MatchString(strings.TrimSpace(line))
}

func changeLines(body []string) []string {
	out := []string{}
	for _, item := range items(body) {
		for _, s := range sentencesOf(item) {
			if line := oneLine(s); line != "" {
				out = append(out, line)
			}
		}
	}
	return out
}

func items(body []string) []string {
	done, open := []string{}, ""
	for _, raw := range body {
		line := oneLine(raw)
		marked := isMarked(line)
		text := unmarked(line)
		switch {
		case text == "":
			done, open = closeItem(done, open), ""
		case open != "" && !marked && continues(open, text):
			open += " " + text
		default:
			done, open = closeItem(done, open), text
		}
	}
	return closeItem(done, open)
}

func closeItem(done []string, open string) []string {
	if open == "" {
		return done
	}
	return slices.Concat(done, []string{open})
}

func continues(before, next string) bool {
	first, _ := utf8.DecodeRuneInString(next)
	last, _ := utf8.DecodeLastRuneInString(before)
	words := strings.Fields(before)
	return unicode.IsLower(first) || strings.ContainsRune(joiningEnds, last) || slices.Contains(joiningWords, strings.ToLower(words[len(words)-1]))
}

func sentencesOf(item string) []string {
	return strings.Split(sentenceBreak.ReplaceAllString(item, "$1\n$2"), "\n")
}

func oneLine(line string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, line)), " ")
}

func isMarked(line string) bool {
	return len(line) > 1 && strings.ContainsRune(bulletMarks, []rune(line)[0]) && strings.HasPrefix(strings.TrimLeft(line, bulletMarks), " ")
}

func unmarked(line string) string {
	if isMarked(line) {
		return strings.TrimSpace(strings.TrimLeft(line, bulletMarks))
	}
	return strings.TrimSpace(line)
}
