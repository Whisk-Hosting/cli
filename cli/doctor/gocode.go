package doctor

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
)

func goTree(f File) (*token.FileSet, *ast.File) {
	fset := token.NewFileSet()
	tree, _ := parser.ParseFile(fset, f.Path, f.Content, parser.SkipObjectResolution)
	return fset, tree
}

func goImports(f File, re *regexp.Regexp) []hit {
	fset, tree := goTree(f)
	if tree == nil {
		return nil
	}
	var out []hit
	for _, imp := range tree.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err == nil && re.MatchString(p) {
			out = append(out, hit{Name: p, File: f.Path, Line: fset.Position(imp.Pos()).Line})
		}
	}
	return out
}

func goText(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

func goJoined(e ast.Expr) []ast.Expr {
	if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.ADD {
		return append(goJoined(b.X), b.Y)
	}
	return []ast.Expr{e}
}

var (
	statementStart = regexp.MustCompile(`(?is)^\s*` + sqlShape)
	valueVerb      = regexp.MustCompile(`%[svdq]`)
)

func goConstants(files []File) map[string]bool {
	out := map[string]bool{}
	for _, f := range files {
		_, tree := goTree(f)
		if tree == nil {
			continue
		}
		ast.Inspect(tree, func(n ast.Node) bool {
			if d, ok := n.(*ast.GenDecl); ok && d.Tok == token.CONST {
				for _, spec := range d.Specs {
					for _, name := range spec.(*ast.ValueSpec).Names {
						out[name.Name] = true
					}
				}
			}
			return true
		})
	}
	return out
}

func goBuildsSQL(e ast.Expr, constants map[string]bool) bool {
	switch n := e.(type) {
	case *ast.CallExpr:
		fn, ok := n.Fun.(*ast.SelectorExpr)
		if !ok || fn.Sel.Name != "Sprintf" || len(n.Args) < 2 {
			return false
		}
		if pkg, ok := fn.X.(*ast.Ident); !ok || pkg.Name != "fmt" {
			return false
		}
		format, ok := goText(n.Args[0])
		return ok && statementStart.MatchString(format) && valueVerb.MatchString(format)
	case *ast.BinaryExpr:
		parts := goJoined(n)
		first, ok := goText(parts[0])
		if !ok || !statementStart.MatchString(first) {
			return false
		}
		for _, p := range parts[1:] {
			if _, literal := goText(p); literal {
				continue
			}
			if name, ok := p.(*ast.Ident); !ok || !constants[name.Name] {
				return true
			}
		}
	}
	return false
}

func goSQLFromStrings(f File, constants map[string]bool) []hit {
	fset, tree := goTree(f)
	if tree == nil {
		return nil
	}
	var out []hit
	ast.Inspect(tree, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok && goBuildsSQL(e, constants) {
			out = append(out, hit{File: f.Path, Line: fset.Position(e.Pos()).Line})
		}
		return true
	})
	return out
}
