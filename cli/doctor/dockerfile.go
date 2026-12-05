package doctor

import (
	"bytes"
	"strings"

	"github.com/moby/buildkit/frontend/dockerfile/parser"
)

type instruction struct {
	Line    int
	Keyword string
	Text    string
	Flags   []string
	Args    []string
	Exec    bool
}

func instructionLines(src []byte) []instruction {
	res, err := parser.Parse(bytes.NewReader(src))
	if err != nil || res.AST == nil {
		return nil
	}
	var out []instruction
	for _, n := range res.AST.Children {
		fields := strings.Fields(n.Original)
		if len(fields) == 0 {
			continue
		}
		in := instruction{Line: n.StartLine, Keyword: strings.ToUpper(n.Value), Flags: n.Flags, Exec: n.Attributes["json"]}
		fields[0] = in.Keyword
		for a := n.Next; a != nil; a = a.Next {
			in.Args = append(in.Args, a.Value)
		}
		for _, h := range n.Heredocs {
			for _, line := range strings.Split(h.Content, "\n") {
				if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
					fields = append(fields, ";", line)
				}
			}
		}
		in.Text = strings.Join(fields, " ")
		out = append(out, in)
	}
	return out
}

func finalStage(ins []instruction) []instruction {
	start := 0
	for i, in := range ins {
		if in.Keyword == "FROM" {
			start = i
		}
	}
	return ins[start:]
}

func stageEnv(ins []instruction) map[string]string {
	env := map[string]string{}
	for _, in := range ins {
		if in.Keyword != "ENV" {
			continue
		}
		for i := 0; i+1 < len(in.Args); i += 3 {
			env[in.Args[i]] = unquoted(in.Args[i+1])
		}
	}
	return env
}

func unquoted(v string) string {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1]
	}
	return v
}

func mountsSecret(dockerfile, name string) bool {
	for _, in := range instructionLines([]byte(dockerfile)) {
		if in.Keyword != "RUN" {
			continue
		}
		for _, flag := range in.Flags {
			opts, ok := strings.CutPrefix(flag, "--mount=")
			if !ok {
				continue
			}
			secret, named := false, false
			for _, opt := range strings.Split(opts, ",") {
				k, v, _ := strings.Cut(opt, "=")
				switch {
				case k == "type" && v == "secret":
					secret = true
				case (k == "id" || k == "env") && v == name:
					named = true
				}
			}
			if secret && named {
				return true
			}
		}
	}
	return false
}
