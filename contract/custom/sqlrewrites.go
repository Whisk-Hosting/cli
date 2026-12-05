//whisk:pure

package custom

func SQLRewrites(sql string) []SQLMove {
	s := &sqlScan{made: map[string]bool{}, was: map[string]string{}}
	var out []SQLMove
	for _, st := range sqlStatements(sqlTokens(upOnly(sql))) {
		c := &sqlCursor{t: st}
		if c.words("alter", "table") {
			out = append(out, s.rewrites(c)...)
		}
		s.statement(st)
	}
	return out
}

func (s *sqlScan) rewrites(c *sqlCursor) []SQLMove {
	line := c.line()
	c.words("if", "exists")
	c.words("only")
	name, ok := c.name()
	if !ok || s.made[name] {
		return nil
	}
	c.skipParens()
	c.punct("*")
	var out []SQLMove
	for _, action := range c.actions() {
		a := &sqlCursor{t: action}
		if !a.words("alter") {
			continue
		}
		a.words("column")
		col, ok := a.ident()
		if !ok {
			continue
		}
		if a.words("type") || a.words("set", "data", "type") {
			out = append(out, SQLMove{Name: name + "." + col, Line: a.lineOr(line)})
		}
	}
	return out
}
