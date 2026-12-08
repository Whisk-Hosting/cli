package purity

import (
	"context"
	"flag"
	"go/scanner"
	"go/token"
	"maps"
	"math"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/tools/go/analysis"
)

var since string

func flags() flag.FlagSet {
	fs := flag.NewFlagSet("purity", flag.ExitOnError)
	fs.StringVar(&since, "since", "", "a git revision: report only the functions changed since it, "+
		"uncommitted changes included")
	return *fs
}

type span struct{ start, end int }

type changes map[string][]span

func changedSince(rev string) changes {
	if rev == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	top, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil
	}
	root := strings.TrimSpace(string(top))
	cmd := exec.CommandContext(ctx, "git", "diff", "-U0", "--no-renames", "--diff-filter=d", rev, "--", "*.go")
	cmd.Dir = root
	diff, err := cmd.Output()
	if err != nil {
		return nil
	}
	others := exec.CommandContext(ctx, "git", "ls-files", "--others", "--exclude-standard", "-z", "--", "*.go")
	others.Dir = root
	added, err := others.Output()
	if err != nil {
		return nil
	}
	return withUntracked(parseDiff(root, string(diff)), root, string(added))
}

func withUntracked(c changes, root, listed string) changes {
	out := maps.Clone(c)
	for _, f := range strings.Split(listed, "\x00") {
		if f != "" {
			out[filepath.Join(root, f)] = []span{{1, math.MaxInt}}
		}
	}
	return out
}

type pending struct {
	file          string
	start, count  int
	removed, kept []string
}

func (h pending) span() (span, bool) {
	if h.file == "" || h.count == 0 || sameCode(h.removed, h.kept) {
		return span{}, false
	}
	return span{h.start, h.start + h.count - 1}, true
}

func parseDiff(root, diff string) changes {
	out := changes{}
	file := ""
	var h pending
	flush := func() {
		if s, ok := h.span(); ok {
			out[h.file] = append(out[h.file], s)
		}
		h = pending{}
	}
	for line := range strings.Lines(diff) {
		line = strings.TrimRight(line, "\n")
		switch {
		case strings.HasPrefix(line, "+++ b/"):
			flush()
			file = filepath.Join(root, line[len("+++ b/"):])
		case strings.HasPrefix(line, "@@") && file != "":
			flush()
			f := strings.Fields(line)
			if len(f) < 3 {
				continue
			}
			start, n := hunk(f[2])
			h = pending{file: file, start: start, count: n}
		case strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---"):
			h.removed = append(h.removed, line[1:])
		case strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++"):
			h.kept = append(h.kept, line[1:])
		}
	}
	flush()
	return out
}

func sameCode(removed, kept []string) bool {
	a, okA := code(removed)
	b, okB := code(kept)
	return okA && okB && slices.Equal(a, b)
}

func code(lines []string) ([]string, bool) {
	src := []byte(strings.Join(lines, "\n"))
	fset := token.NewFileSet()
	failed := false
	var s scanner.Scanner
	s.Init(fset.AddFile("", -1, len(src)), src, func(token.Position, string) { failed = true }, 0)
	var out []string
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return out, !failed
		}
		if tok == token.SEMICOLON && lit == "\n" {
			continue
		}
		out = append(out, tok.String()+lit)
	}
}

func hunk(s string) (int, int) {
	s = strings.TrimPrefix(s, "+")
	start, count, found := strings.Cut(s, ",")
	a, err := strconv.Atoi(start)
	if err != nil {
		return 0, 0
	}
	if !found {
		return a, 1
	}
	n, err := strconv.Atoi(count)
	if err != nil {
		return 0, 0
	}
	return a, n
}

func (c changes) touches(file string, start, end int) bool {
	if c == nil {
		return true
	}
	for _, s := range c[file] {
		if s.start <= end && start <= s.end {
			return true
		}
	}
	return false
}

func (p *pkgState) report(d analysis.Diagnostic) {
	if p.scope {
		p.pass.Report(d)
	}
}
