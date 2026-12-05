//whisk:pure

package loghide

import (
	"fmt"
	"strings"
)

type Rules struct {
	Fields   []string `json:"fields"`
	Patterns []string `json:"patterns"`
	Cards    bool     `json:"card_numbers"`
	Emails   bool     `json:"email_addresses"`
}

const (
	MaxFields       = 50
	MaxPatterns     = 20
	MaxNameLength   = 64
	MaxPattern      = 64
	MinPlaceholders = 4
)

func (r Rules) Empty() bool {
	return len(r.Fields) == 0 && len(r.Patterns) == 0 && !r.Cards && !r.Emails
}

type Problem struct {
	Entry   string
	Message string
	Fix     string
}

func (p *Problem) Error() string { return p.Message }

func Normalize(r Rules) (Rules, *Problem) {
	out := Rules{Fields: []string{}, Patterns: []string{}, Cards: r.Cards, Emails: r.Emails}
	seen := map[string]bool{}
	for _, f := range r.Fields {
		f = asciiLower(strings.TrimSpace(f))
		if f == "" || seen["f"+f] {
			continue
		}
		if !ValidName(f) {
			return Rules{}, &Problem{f, fmt.Sprintf("%q is not a field name.", f), fmt.Sprintf("Use up to %d letters, digits, dots, dashes and underscores, such as tax_number.", MaxNameLength)}
		}
		seen["f"+f] = true
		out.Fields = append(out.Fields, f)
	}
	for _, p := range r.Patterns {
		p = strings.TrimSpace(p)
		if p == "" || seen["p"+p] {
			continue
		}
		if !ValidPattern(p) {
			return Rules{}, &Problem{p, fmt.Sprintf("%q is not a pattern.", p), fmt.Sprintf("Use # for a digit and ? for a letter, with at least %d of them and up to %d characters, such as ###-##-####.", MinPlaceholders, MaxPattern)}
		}
		seen["p"+p] = true
		out.Patterns = append(out.Patterns, p)
	}
	if len(out.Fields) > MaxFields {
		return Rules{}, &Problem{"", fmt.Sprintf("A business hides up to %d fields.", MaxFields), "Remove the fields you need least."}
	}
	if len(out.Patterns) > MaxPatterns {
		return Rules{}, &Problem{"", fmt.Sprintf("A business hides up to %d patterns.", MaxPatterns), "Remove the patterns you need least."}
	}
	return out, nil
}

func ValidName(name string) bool {
	if name == "" || len(name) > MaxNameLength {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if !(c >= 'a' && c <= 'z' || isDigit(c) || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

func ValidPattern(p string) bool {
	if len(p) > MaxPattern {
		return false
	}
	holes := 0
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c < 0x20 || c >= 0x7f {
			return false
		}
		if c == '#' || c == '?' {
			holes++
		}
	}
	return holes >= MinPlaceholders
}

func Mask(name string) string { return "[HIDDEN:" + name + "]" }

var CardShapes = []string{"#### #### #### ####", "####-####-####-####", "#### ###### #####", "####-######-#####"}

func Hide(message string, r Rules) string {
	for _, f := range r.Fields {
		message = hideField(message, f)
	}
	for _, p := range r.Patterns {
		message = hideShape(message, p, Mask("pattern"), nil)
	}
	if r.Cards {
		for _, s := range CardShapes {
			message = hideShape(message, s, Mask("card"), luhn)
		}
		message = hideCardRuns(message)
	}
	if r.Emails {
		message = hideEmails(message)
	}
	return message
}

func hideField(m, name string) string {
	lower := asciiLower(m)
	mask := Mask(name)
	var b strings.Builder
	from, i := 0, 0
	for {
		j := strings.Index(lower[i:], name)
		if j < 0 {
			break
		}
		p := i + j
		i = p + 1
		if p > 0 && isWord(m[p-1]) {
			continue
		}
		q := p + len(name)
		if q < len(m) && (m[q] == '"' || m[q] == '\'') {
			q++
		}
		q = skipSpaces(m, q)
		if q >= len(m) || (m[q] != ':' && m[q] != '=') {
			continue
		}
		q = skipSpaces(m, q+1)
		if q < len(m) && (m[q] == '"' || m[q] == '\'') {
			end := closingQuote(m, q)
			b.WriteString(m[from : q+1])
			b.WriteString(mask)
			if end < len(m) {
				b.WriteByte(m[end])
				from, i = end+1, end+1
			} else {
				from, i = len(m), len(m)
			}
			continue
		}
		k := q
		for k < len(m) && !stopsBare(m[k]) {
			k++
		}
		if k == q {
			continue
		}
		b.WriteString(m[from:q])
		b.WriteString(mask)
		from, i = k, k
	}
	if from == 0 {
		return m
	}
	b.WriteString(m[from:])
	return b.String()
}

func closingQuote(m string, q int) int {
	k := q + 1
	for k < len(m) {
		switch m[k] {
		case '\\':
			k += 2
		case m[q]:
			return k
		default:
			k++
		}
	}
	return len(m)
}

func skipSpaces(m string, i int) int {
	for i < len(m) && (m[i] == ' ' || m[i] == '\t') {
		i++
	}
	return i
}

func stopsBare(c byte) bool {
	switch c {
	case ' ', '\t', '\r', '\n', ',', ';', '&', '{', '}', '[', ']', '(', ')', '"', '\'':
		return true
	}
	return false
}

func hideShape(m, shape, mask string, check func(string) bool) string {
	var b strings.Builder
	from := 0
	for p := 0; p+len(shape) <= len(m); {
		e := p + len(shape)
		if !shapeAt(m, p, shape) || (p > 0 && isAlnum(m[p-1])) || (e < len(m) && isAlnum(m[e])) || (check != nil && !check(m[p:e])) {
			p++
			continue
		}
		b.WriteString(m[from:p])
		b.WriteString(mask)
		from, p = e, e
	}
	if from == 0 {
		return m
	}
	b.WriteString(m[from:])
	return b.String()
}

func shapeAt(m string, p int, shape string) bool {
	for k := 0; k < len(shape); k++ {
		c, s := m[p+k], shape[k]
		switch s {
		case '#':
			if !isDigit(c) {
				return false
			}
		case '?':
			if !isLetter(c) {
				return false
			}
		default:
			if lowerByte(c) != lowerByte(s) {
				return false
			}
		}
	}
	return true
}

func hideCardRuns(m string) string {
	var b strings.Builder
	from := 0
	for p := 0; p < len(m); {
		if !isDigit(m[p]) {
			p++
			continue
		}
		e := p
		for e < len(m) && isDigit(m[e]) {
			e++
		}
		n := e - p
		if n >= 13 && n <= 19 && (p == 0 || !isLetter(m[p-1])) && (e == len(m) || !isLetter(m[e])) && luhn(m[p:e]) {
			b.WriteString(m[from:p])
			b.WriteString(Mask("card"))
			from = e
		}
		p = e
	}
	if from == 0 {
		return m
	}
	b.WriteString(m[from:])
	return b.String()
}

func luhn(s string) bool {
	sum, double := 0, false
	for i := len(s) - 1; i >= 0; i-- {
		if !isDigit(s[i]) {
			continue
		}
		d := int(s[i] - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}

func hideEmails(m string) string {
	var b strings.Builder
	from := 0
	for p := 0; p < len(m); p++ {
		if m[p] != '@' {
			continue
		}
		l := p
		for l > from && isLocal(m[l-1]) {
			l--
		}
		r := p + 1
		for r < len(m) && (isAlnum(m[r]) || m[r] == '.' || m[r] == '-') {
			r++
		}
		for r > p+1 && m[r-1] == '.' {
			r--
		}
		if l == p || !emailDomain(m[p+1:r]) {
			continue
		}
		b.WriteString(m[from:l])
		b.WriteString(Mask("email"))
		from = r
		p = r - 1
	}
	if from == 0 {
		return m
	}
	b.WriteString(m[from:])
	return b.String()
}

func emailDomain(d string) bool {
	dot := strings.LastIndexByte(d, '.')
	if dot <= 0 || len(d)-dot-1 < 2 {
		return false
	}
	for i := dot + 1; i < len(d); i++ {
		if !isLetter(d[i]) {
			return false
		}
	}
	return true
}

func isLocal(c byte) bool {
	return isAlnum(c) || c == '.' || c == '_' || c == '%' || c == '+' || c == '-'
}

func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isAlnum(c byte) bool  { return isDigit(c) || isLetter(c) }
func isWord(c byte) bool   { return isAlnum(c) || c == '_' }

func lowerByte(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		b[i] = lowerByte(c)
	}
	return string(b)
}
