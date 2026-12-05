//whisk:pure

package custom

import "strings"

type SQLMove struct {
	Name string `json:"name"`
	To   string `json:"to,omitempty"`
	Line int    `json:"line"`
}

func SQLMoves(sql string) []SQLMove {
	s := &sqlScan{made: map[string]bool{}, was: map[string]string{}}
	for _, st := range sqlStatements(sqlTokens(upOnly(sql))) {
		s.statement(st)
	}
	out := make([]SQLMove, 0, len(s.moves))
	for _, m := range s.moves {
		if !(m.replaceable && s.made[m.Name]) {
			out = append(out, m.SQLMove)
		}
	}
	return out
}

func upOnly(sql string) string {
	lines := strings.Split(sql, "\n")
	down := false
	for i, l := range lines {
		switch strings.ToLower(strings.Join(strings.Fields(l), " ")) {
		case "-- +goose down", "-- migrate:down":
			down = true
		case "-- +goose up", "-- migrate:up":
			down = false
		}
		if down {
			lines[i] = ""
		}
	}
	return strings.Join(lines, "\n")
}

type sqlScan struct {
	made  map[string]bool
	was   map[string]string
	moves []sqlMoveAt
}

type sqlMoveAt struct {
	SQLMove
	replaceable bool
}

func (s *sqlScan) gone(of, what, to string, line int, replaceable bool) {
	name := what
	if of != "" {
		name = of + "." + what
	}
	madeHere := s.made[name] || of != "" && s.made[of]
	delete(s.made, name)
	if madeHere {
		if to != "" {
			s.made[to] = true
		}
		return
	}
	before := s.before(name)
	if of != "" {
		before = s.before(of) + "." + what
		if w, ok := s.was[name]; ok {
			before = w
		}
	}
	if to != "" {
		s.was[to] = before
	}
	s.moves = append(s.moves, sqlMoveAt{SQLMove{before, to, line}, replaceable})
}

func (s *sqlScan) before(n string) string {
	if w, ok := s.was[n]; ok {
		return w
	}
	return n
}

func (s *sqlScan) statement(t []sqlToken) {
	c := &sqlCursor{t: t}
	switch {
	case c.words("drop"):
		s.drop(c)
	case c.words("alter"):
		s.alter(c)
	case c.words("create"):
		s.create(c)
	}
}

var replaceableKinds = []string{"view", "function", "procedure", "type", "domain"}

func (c *sqlCursor) kind() string {
	c.words("materialized")
	for _, k := range append([]string{"table"}, replaceableKinds...) {
		if c.words(k) {
			return k
		}
	}
	return ""
}

func (s *sqlScan) drop(c *sqlCursor) {
	line := c.line()
	kind := c.kind()
	if kind == "" && c.words("schema") {
		kind = "table"
	}
	if kind == "" {
		return
	}
	c.words("if", "exists")
	for {
		name, ok := c.name()
		if !ok {
			return
		}
		c.skipParens()
		s.gone("", name, "", line, kind != "table")
		if !c.punct(",") {
			return
		}
	}
}

func (s *sqlScan) alter(c *sqlCursor) {
	line := c.line()
	kind := c.kind()
	if kind == "" {
		return
	}
	c.words("if", "exists")
	c.words("only")
	name, ok := c.name()
	if !ok {
		return
	}
	c.skipParens()
	c.punct("*")
	if kind != "table" {
		s.alterOther(c, name, kind, line)
		return
	}
	for _, action := range c.actions() {
		a := &sqlCursor{t: action}
		switch {
		case a.words("set", "schema"):
			if to, ok := a.ident(); ok {
				s.gone("", name, inSchema(to, name), line, false)
			}
		case a.words("drop"):
			if a.words("constraint") {
				continue
			}
			a.words("column")
			a.words("if", "exists")
			if col, ok := a.ident(); ok {
				s.gone(name, col, "", a.lineOr(line), false)
			}
		case a.words("rename"):
			s.renameInTable(a, name, line)
		case a.words("add"):
			if a.words("constraint") || a.words("primary") || a.words("unique") || a.words("foreign") || a.words("check") || a.words("exclude") {
				continue
			}
			a.words("column")
			a.words("if", "not", "exists")
			if col, ok := a.ident(); ok {
				s.made[name+"."+col] = true
			}
		}
	}
}

func (s *sqlScan) renameInTable(a *sqlCursor, table string, line int) {
	if a.words("to") {
		if to, ok := a.ident(); ok {
			s.gone("", table, renamed(table, to), line, false)
		}
		return
	}
	if a.words("constraint") {
		return
	}
	a.words("column")
	at := a.lineOr(line)
	col, ok := a.ident()
	if ok && a.words("to") {
		if to, ok := a.ident(); ok {
			s.gone(table, col, table+"."+to, at, false)
		}
	}
}

func (s *sqlScan) alterOther(c *sqlCursor, name, kind string, line int) {
	if c.words("set", "schema") {
		if to, ok := c.ident(); ok {
			s.gone("", name, inSchema(to, name), line, true)
		}
		return
	}
	if !c.words("rename") {
		return
	}
	switch {
	case c.words("to"):
		if to, ok := c.ident(); ok {
			s.gone("", name, renamed(name, to), line, true)
		}
	case kind == "type" && c.words("value"):
		from, ok := c.str()
		if ok && c.words("to") {
			if to, ok := c.str(); ok {
				s.gone(name, from, name+"."+to, line, false)
			}
		}
	default:
		_ = c.words("column") || c.words("attribute")
		col, ok := c.ident()
		if ok && c.words("to") {
			if to, ok := c.ident(); ok {
				s.gone(name, col, name+"."+to, line, false)
			}
		}
	}
}

func renamed(name, to string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[:i+1] + to
	}
	return to
}

func inSchema(schema, name string) string {
	last := name[strings.LastIndex(name, ".")+1:]
	if schema == "public" {
		return last
	}
	return schema + "." + last
}

func (s *sqlScan) create(c *sqlCursor) {
	c.words("or", "replace")
	for more := true; more; {
		more = c.words("temp") || c.words("temporary") || c.words("unlogged") || c.words("recursive")
	}
	if c.kind() == "" && !c.words("schema") {
		return
	}
	c.words("if", "not", "exists")
	if name, ok := c.name(); ok {
		s.made[name] = true
	}
}

type sqlToken struct {
	kind byte
	text string
	line int
}

func sqlTokens(sql string) []sqlToken {
	var out []sqlToken
	line := 1
	for i := 0; i < len(sql); {
		tok, n := sqlNext(sql[i:])
		if tok.kind != 0 {
			tok.line = line
			out = append(out, tok)
		}
		line += strings.Count(sql[i:i+n], "\n")
		i += n
	}
	return out
}

func sqlNext(s string) (sqlToken, int) {
	switch ch := s[0]; {
	case ch == ' ' || ch == '\t' || ch == '\r' || ch == '\f' || ch == '\n':
		return sqlToken{}, 1
	case strings.HasPrefix(s, "--"):
		if end := strings.IndexByte(s, '\n'); end >= 0 {
			return sqlToken{}, end
		}
		return sqlToken{}, len(s)
	case strings.HasPrefix(s, "/*"):
		return sqlToken{}, blockComment(s)
	case ch == '\'':
		text, n := quoted(s, '\'', false)
		return sqlToken{kind: 's', text: text}, n
	case ch == '"':
		text, n := quoted(s, '"', false)
		return sqlToken{kind: 'q', text: text}, n
	case ch == '$' && dollarTag(s) != "":
		return dollarQuoted(s)
	case isWordStart(ch):
		return sqlWord(s)
	}
	return sqlToken{kind: 'p', text: s[:1]}, 1
}

func blockComment(s string) int {
	depth := 0
	for i := 0; i < len(s); {
		switch {
		case strings.HasPrefix(s[i:], "/*"):
			depth, i = depth+1, i+2
		case strings.HasPrefix(s[i:], "*/"):
			depth, i = depth-1, i+2
		default:
			i++
		}
		if depth == 0 {
			return i
		}
	}
	return len(s)
}

func dollarQuoted(s string) (sqlToken, int) {
	tag := dollarTag(s)
	body := s[len(tag):]
	if end := strings.Index(body, tag); end >= 0 {
		return sqlToken{kind: 's', text: body[:end]}, len(tag) + end + len(tag)
	}
	return sqlToken{kind: 's', text: body}, len(s)
}

func sqlWord(s string) (sqlToken, int) {
	j := 1
	for j < len(s) && isWordPart(s[j]) {
		j++
	}
	word := strings.ToLower(s[:j])
	if (word == "e" || word == "x" || word == "b" || word == "n") && strings.HasPrefix(s[j:], "'") {
		text, n := quoted(s[j:], '\'', word == "e")
		return sqlToken{kind: 's', text: text}, j + n
	}
	return sqlToken{kind: 'w', text: word}, j
}

func quoted(s string, q byte, backslash bool) (string, int) {
	var b strings.Builder
	i := 1
	for i < len(s) {
		switch {
		case backslash && s[i] == '\\' && i+1 < len(s):
			b.WriteByte(s[i+1])
			i += 2
		case s[i] == q && i+1 < len(s) && s[i+1] == q:
			b.WriteByte(q)
			i += 2
		case s[i] == q:
			return b.String(), i + 1
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String(), len(s)
}

func dollarTag(s string) string {
	for j := 1; j < len(s); j++ {
		switch {
		case s[j] == '$':
			return s[:j+1]
		case !isWordPart(s[j]) || j == 1 && s[j] >= '0' && s[j] <= '9':
			return ""
		}
	}
	return ""
}

func isWordStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func isWordPart(c byte) bool { return isWordStart(c) || c >= '0' && c <= '9' || c == '$' }

func sqlStatements(t []sqlToken) [][]sqlToken {
	var out [][]sqlToken
	start := 0
	for i, tok := range t {
		if tok.kind == 'p' && tok.text == ";" {
			if i > start {
				out = append(out, t[start:i])
			}
			start = i + 1
		}
	}
	if start < len(t) {
		out = append(out, t[start:])
	}
	return out
}

type sqlCursor struct {
	t []sqlToken
	i int
}

func (c *sqlCursor) line() int { return c.lineOr(0) }

func (c *sqlCursor) lineOr(line int) int {
	if c.i < len(c.t) {
		return c.t[c.i].line
	}
	if len(c.t) > 0 {
		return c.t[len(c.t)-1].line
	}
	return line
}

func (c *sqlCursor) words(ws ...string) bool {
	if c.i+len(ws) > len(c.t) {
		return false
	}
	for k, w := range ws {
		if tok := c.t[c.i+k]; tok.kind != 'w' || tok.text != w {
			return false
		}
	}
	c.i += len(ws)
	return true
}

func (c *sqlCursor) punct(p string) bool {
	if c.i < len(c.t) && c.t[c.i].kind == 'p' && c.t[c.i].text == p {
		c.i++
		return true
	}
	return false
}

func (c *sqlCursor) ident() (string, bool) {
	if c.i < len(c.t) && (c.t[c.i].kind == 'w' || c.t[c.i].kind == 'q') {
		c.i++
		return c.t[c.i-1].text, true
	}
	return "", false
}

func (c *sqlCursor) str() (string, bool) {
	if c.i < len(c.t) && c.t[c.i].kind == 's' {
		c.i++
		return c.t[c.i-1].text, true
	}
	return "", false
}

func (c *sqlCursor) name() (string, bool) {
	first, ok := c.ident()
	if !ok {
		return "", false
	}
	parts := []string{first}
	for c.punct(".") {
		next, ok := c.ident()
		if !ok {
			return "", false
		}
		parts = append(parts, next)
	}
	if len(parts) > 1 && parts[0] == "public" {
		parts = parts[1:]
	}
	return strings.Join(parts, "."), true
}

func (c *sqlCursor) skipParens() {
	if !c.punct("(") {
		return
	}
	for depth := 1; c.i < len(c.t) && depth > 0; c.i++ {
		switch tok := c.t[c.i]; {
		case tok.kind == 'p' && tok.text == "(":
			depth++
		case tok.kind == 'p' && tok.text == ")":
			depth--
		}
	}
}

func (c *sqlCursor) actions() [][]sqlToken {
	var out [][]sqlToken
	start, depth := c.i, 0
	for i := c.i; i < len(c.t); i++ {
		tok := c.t[i]
		if tok.kind != 'p' {
			continue
		}
		switch tok.text {
		case "(":
			depth++
		case ")":
			depth--
		case ",":
			if depth == 0 {
				out = append(out, c.t[start:i])
				start = i + 1
			}
		}
	}
	return append(out, c.t[start:])
}
