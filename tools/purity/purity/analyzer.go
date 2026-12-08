package purity

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/ssa"
)

var Analyzer = &analysis.Analyzer{
	Flags:      flags(),
	Name:       "purity",
	Doc:        "rejects mutation, and functions that both decide and reach outside their arguments",
	Run:        run,
	Requires:   []*analysis.Analyzer{buildssa.Analyzer},
	FactTypes:  []analysis.Fact{(*funcFact)(nil), (*globalFact)(nil)},
	ResultType: reflect.TypeFor[Result](),
}

type Result []Verdict

type Verdict struct {
	Func      string
	Class     string
	Mutations int
}

func run(pass *analysis.Pass) (any, error) {
	if _, ok := primitiveOf(pass.Pkg.Path()); ok {
		return Result{}, nil
	}
	built := pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA)
	p := &pkgState{
		pass: pass, ssaPkg: built.Pkg, local: map[*ssa.Function]Summary{},
		byObj: map[*types.Func]*ssa.Function{}, mutable: map[*ssa.Global]bool{},
		taint: map[*ssa.Global]globalFact{}, synth: map[*ssa.Function]*Summary{},
		points:  map[*ssa.Global][]*ssa.Global{},
		changes: changedSince(since), scrambled: map[token.Pos]bool{},
	}
	for _, fn := range built.SrcFuncs {
		if obj, ok := fn.Object().(*types.Func); ok && fn.Parent() == nil {
			p.byObj[obj] = fn
		}
	}
	funcs := built.SrcFuncs
	if init := built.Pkg.Func("init"); init != nil {
		funcs = append([]*ssa.Function{init}, funcs...)
	}
	p.infer(funcs)
	for obj, fn := range p.byObj {
		if obj.Name() == "init" || obj.Name() == "_" {
			continue
		}
		s := p.local[fn]
		pass.ExportObjectFact(obj, &funcFact{S: s})
	}
	for _, m := range built.Pkg.Members {
		g, ok := m.(*ssa.Global)
		if !ok {
			continue
		}
		obj, ok := g.Object().(*types.Var)
		if !ok {
			continue
		}
		t := p.taint[g]
		if p.mutable[g] || t.Taint != 0 {
			pass.ExportObjectFact(obj, &globalFact{Mutable: p.mutable[g], Taint: t.Taint, Witness: t.Witness})
		}
	}
	res := check(p)
	if dir := os.Getenv("PURITY_STATS"); dir != "" && len(res) > 0 {
		writeStats(dir, pass.Pkg.Path(), res)
	}
	return res, nil
}

func writeStats(dir, pkg string, res Result) {
	var b strings.Builder
	for _, v := range res {
		fmt.Fprintf(&b, "%s\t%s\t%s\t%d\n", pkg, v.Func, v.Class, v.Mutations)
	}
	name := filepath.Join(dir, strings.NewReplacer("/", "_", ".", "_").Replace(pkg)+".tsv")
	_ = os.WriteFile(name, []byte(b.String()), 0o644)
}

func checked(pass *analysis.Pass, f *ast.File) bool {
	name := pass.Fset.File(f.Pos()).Name()
	return !strings.HasSuffix(name, "_test.go") && !ast.IsGenerated(f)
}

const shellMarker = "//purity:shell"

func shellFile(f *ast.File) bool {
	for _, g := range f.Comments {
		if g.Pos() >= f.Package {
			return false
		}
		for _, c := range g.List {
			if strings.TrimSpace(c.Text) == shellMarker {
				return true
			}
		}
	}
	return false
}

func check(p *pkgState) Result {
	var out Result
	for _, f := range p.pass.Files {
		if !checked(p.pass, f) {
			continue
		}
		name := p.pass.Fset.File(f.Pos()).Name()
		shell := shellFile(f)
		acts := false
		touched := false
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			p.scope = p.changes.touches(name, p.pass.Fset.Position(fd.Pos()).Line, p.pass.Fset.Position(fd.End()).Line)
			touched = touched || p.scope
			v := p.checkFunc(fd, shell)
			acts = acts || v.Class != "pure"
			out = append(out, v)
		}
		p.scope = touched
		if shell && !acts {
			p.report(analysis.Diagnostic{
				Pos:      f.Name.Pos(),
				Category: "PURE_SHELL_PURE",
				Message: "PURE_SHELL_PURE: " + filepath.Base(name) + " says it is a shell, but nothing in it " +
					"reaches outside its arguments. Fix: remove its " + shellMarker + " line.",
			})
		}
	}
	return out
}

func (p *pkgState) checkFunc(fd *ast.FuncDecl, shell bool) Verdict {
	obj, _ := p.pass.TypesInfo.Defs[fd.Name].(*types.Func)
	v := Verdict{Func: fd.Name.Name, Class: "pure"}
	if fd.Recv != nil && len(fd.Recv.List) > 0 {
		v.Func = recvName(fd.Recv.List[0].Type) + "." + fd.Name.Name
	}
	v.Mutations = p.mutations(fd.Body, shell)
	fn := p.byObj[obj]
	if fn == nil || fd.Name.Name == "init" {
		return v
	}
	s := p.local[fn]
	if fd.Recv != nil && writerContract(obj.Name(), obj.Signature()) && s.MutParams&2 != 0 {
		p.report(analysis.Diagnostic{
			Pos:      fd.Name.Pos(),
			Category: "PURE_TRUSTED_METHOD",
			Message: "PURE_TRUSTED_METHOD: " + v.Func + " changes the bytes it is given. Callers that hold " +
				"only an io.Writer trust Write to leave them as they are. Fix: write from the bytes without " +
				"changing them.",
		})
	}
	if s.Effects == 0 {
		return v
	}
	if !shell {
		v.Class = "impure"
		k := first(s.Effects)
		p.report(analysis.Diagnostic{
			Pos:      fd.Name.Pos(),
			Category: k.code,
			Message: k.code + ": " + v.Func + " is not pure: it " + describe(s.Effects) + " (" + s.Witness +
				"). Fix: " + k.fix + ", or move it into a file that starts " + shellMarker + ".",
		})
		return v
	}
	v.Class = "shell"
	if fd.Recv != nil && trusted[fd.Name.Name] {
		p.report(analysis.Diagnostic{
			Pos:      fd.Name.Pos(),
			Category: "PURE_TRUSTED_METHOD",
			Message: "PURE_TRUSTED_METHOD: " + v.Func + " " + describe(s.Effects) + " (" + s.Witness +
				"). Callers that hold only an interface cannot see behind Error and String, so they must " +
				"be pure. Fix: compute the text without effects.",
		})
	}
	at, ok := decision(p.pass.TypesInfo, fd.Body)
	if !ok {
		return v
	}
	v.Class = "decides"
	p.report(analysis.Diagnostic{
		Pos:      fd.Name.Pos(),
		Category: "PURE_SHELL_DECIDES",
		Message: "PURE_SHELL_DECIDES: " + v.Func + " is in a shell file and decides on line " +
			strconv.Itoa(p.pass.Fset.Position(at.Pos()).Line) + ". A shell may only call, check errors and " +
			"run steps. Fix: move the decision into a pure function.",
	})
	return v
}

func recvName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return recvName(t.X)
	case *ast.IndexExpr:
		return recvName(t.X)
	case *ast.IndexListExpr:
		return recvName(t.X)
	case *ast.Ident:
		return t.Name
	}
	return "?"
}
