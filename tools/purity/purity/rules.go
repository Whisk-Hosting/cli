package purity

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const mutationFix = " Fix: build a new value instead."

func (p *pkgState) mutation(n ast.Node, what string) {
	p.report(analysis.Diagnostic{
		Pos:      n.Pos(),
		Category: "PURE_MUTATION",
		Message:  "PURE_MUTATION: " + what + "." + mutationFix,
	})
}

func (p *pkgState) mutations(body *ast.BlockStmt, shell bool) int {
	info := p.pass.TypesInfo
	p.zero = zeros(info, body)
	p.built = nil
	if shell {
		p.built = built(info, body)
	}
	count := 0
	report := func(n ast.Node, what string) {
		count++
		p.mutation(n, what)
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			p.assign(n, report)
		case *ast.IncDecStmt:
			report(n, n.Tok.String()+" changes "+text(n.X))
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				report(n, "the loop reassigns "+text(n.Key))
			}
		case *ast.CallExpr:
			p.callMutation(info, n, report)
		}
		return true
	})
	return count
}

func (p *pkgState) assign(n *ast.AssignStmt, report func(ast.Node, string)) {
	info := p.pass.TypesInfo
	for _, l := range n.Lhs {
		id, isIdent := ast.Unparen(l).(*ast.Ident)
		if isIdent && id.Name == "_" {
			continue
		}
		if n.Tok == token.DEFINE {
			if info.Defs[id] != nil || info.Uses[id] == nil {
				continue
			}
			if obj := info.Uses[id]; obj != nil && isError(obj.Type()) {
				continue
			}
			report(l, ":= reassigns "+id.Name)
			continue
		}
		if isIdent {
			report(l, "reassigns "+id.Name)
			continue
		}
		if p.handle(info, l) {
			continue
		}
		report(l, "writes into "+text(l))
	}
}

func isError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

func (p *pkgState) callMutation(info *types.Info, call *ast.CallExpr, report func(ast.Node, string)) {
	if builtinMutation(info, call, report) {
		return
	}
	fn, _ := typeutil.Callee(info, call).(*types.Func)
	if fn == nil {
		return
	}
	fn = fn.Origin()
	s := p.funcSummary(fn)
	if abstract(fn) {
		s.MutParams |= p.invokeWrites(fn) << 1
		if p.scrambled[call.Lparen] {
			s.MutParams |= 1 << 1
		}
		for i, a := range call.Args {
			if i < 31 && wrapped(info, fn, i, a) {
				s.MutParams |= 1 << (i + 1)
			}
		}
	}
	if s.MutParams == 0 && s.CallParams == 0 {
		return
	}
	_, prim := primitiveOf(pkgPath(fn))
	for i, a := range callArgs(info, call, fn) {
		if i >= 32 || !pointers(info.TypeOf(a)) || (prim && !global(info, a) && !p.aliasesGlobal(info, a)) || p.handle(info, a) {
			continue
		}
		if s.MutParams&(1<<i) != 0 && !p.filled(a) {
			report(a, text(call.Fun)+" changes "+text(a))
		} else if s.CallParams&(1<<i) != 0 && interfaceParam(fn, i) && !p.filled(a) && p.methodsChange(info.TypeOf(a), runs(fn, i)) {
			report(a, text(call.Fun)+" changes "+text(a)+" through its methods")
		}
	}
}

func builtinMutation(info *types.Info, call *ast.CallExpr, report func(ast.Node, string)) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	b, ok := info.Uses[id].(*types.Builtin)
	if !ok {
		return false
	}
	if len(call.Args) == 0 {
		return true
	}
	switch b.Name() {
	case "append":
		if !fresh(info, call.Args[0]) {
			report(call, "append can write into the spare room of "+text(call.Args[0]))
		}
	case "copy", "clear", "delete":
		report(call, b.Name()+" changes "+text(call.Args[0]))
	}
	return true
}

func callArgs(info *types.Info, call *ast.CallExpr, fn *types.Func) []ast.Expr {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || fn.Signature().Recv() == nil {
		return call.Args
	}
	if selection := info.Selections[sel]; selection != nil && selection.Kind() == types.MethodVal {
		return append([]ast.Expr{sel.X}, call.Args...)
	}
	return call.Args
}

func (p *pkgState) funcSummary(fn *types.Func) Summary {
	if f, ok := p.byObj[fn]; ok {
		return p.local[f]
	}
	if fn.Pkg() == p.pass.Pkg {
		return Summary{}
	}
	return p.imported(fn)
}

func fresh(info *types.Info, e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return x.Name == "nil" && info.Uses[x] == types.Universe.Lookup("nil")
	case *ast.CompositeLit:
		return true
	case *ast.CallExpr:
		if fn, ok := typeutil.Callee(info, x).(*types.Func); ok {
			return fn.Origin().FullName() == "slices.Clip"
		}
	}
	return false
}

func (p *pkgState) filled(e ast.Expr) bool {
	info := p.pass.TypesInfo
	u, ok := ast.Unparen(e).(*ast.UnaryExpr)
	if !ok || u.Op != token.AND {
		return false
	}
	id, ok := ast.Unparen(u.X).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := info.Uses[id].(*types.Var)
	return ok && p.zero[v]
}

func (p *pkgState) aliasesGlobal(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn, _ := typeutil.Callee(info, call).(*types.Func)
	if fn == nil {
		return false
	}
	s := p.funcSummary(fn.Origin())
	if slices.ContainsFunc(s.AliasGlobals, func(g string) bool { return !slices.Contains(s.AliasSentinels, g) }) {
		return true
	}
	for i, a := range callArgs(info, call, fn) {
		if i < 32 && s.AliasParams&(1<<i) != 0 && (global(info, a) || p.aliasesGlobal(info, a)) {
			return true
		}
	}
	return false
}

func (p *pkgState) handle(info *types.Info, e ast.Expr) bool {
	if p.built == nil {
		return false
	}
	if call, ok := ast.Unparen(e).(*ast.CallExpr); ok {
		fn, _ := typeutil.Callee(info, call).(*types.Func)
		return fn != nil && !p.aliasesGlobal(info, e) && p.passesHandles(info, call, fn)
	}
	if global(info, e) {
		return false
	}
	v := baseVar(info, e)
	if v != nil && v.Parent() == v.Pkg().Scope() {
		return false
	}
	return v == nil || !p.built[v]
}

func (p *pkgState) passesHandles(info *types.Info, call *ast.CallExpr, fn *types.Func) bool {
	s := p.funcSummary(fn.Origin())
	for i, a := range callArgs(info, call, fn) {
		if i < 32 && s.AliasParams&(1<<i) != 0 && pointers(info.TypeOf(a)) && !p.handle(info, a) {
			return false
		}
	}
	return true
}

func baseVar(info *types.Info, e ast.Expr) *types.Var {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, _ := info.Uses[x].(*types.Var)
		return v
	case *ast.UnaryExpr:
		return baseVar(info, x.X)
	case *ast.SelectorExpr:
		return baseVar(info, x.X)
	case *ast.IndexExpr:
		return baseVar(info, x.X)
	case *ast.SliceExpr:
		return baseVar(info, x.X)
	case *ast.StarExpr:
		return baseVar(info, x.X)
	}
	return nil
}

func built(info *types.Info, body *ast.BlockStmt) map[*types.Var]bool {
	out := map[*types.Var]bool{}
	mark := func(id *ast.Ident, value ast.Expr) {
		if v, ok := info.Defs[id].(*types.Var); ok && (value == nil || makes(info, value)) {
			out[v] = true
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ValueSpec:
			for i, id := range n.Names {
				mark(id, valueAt(n.Values, i, len(n.Names)))
			}
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE {
				return true
			}
			for i, l := range n.Lhs {
				if id, ok := l.(*ast.Ident); ok {
					if value := valueAt(n.Rhs, i, len(n.Lhs)); value != nil {
						mark(id, value)
					}
				}
			}
		}
		return true
	})
	return out
}

func valueAt(values []ast.Expr, i, names int) ast.Expr {
	if len(values) != names {
		if len(values) == 0 {
			return nil
		}
		return values[0]
	}
	return values[i]
}

func makes(info *types.Info, e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.CompositeLit:
		return true
	case *ast.UnaryExpr:
		return x.Op == token.AND && makes(info, x.X)
	case *ast.CallExpr:
		if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok {
			if b, ok := info.Uses[id].(*types.Builtin); ok {
				return b.Name() == "make" || b.Name() == "new"
			}
		}
	}
	return false
}

func zeros(info *types.Info, body *ast.BlockStmt) map[*types.Var]bool {
	declared := map[*types.Var]bool{}
	addressed := map[*types.Var]int{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ValueSpec:
			for _, id := range x.Names {
				if v, ok := info.Defs[id].(*types.Var); ok && len(x.Values) == 0 {
					declared[v] = true
				}
			}
		case *ast.UnaryExpr:
			if id, ok := ast.Unparen(x.X).(*ast.Ident); ok && x.Op == token.AND {
				if v, ok := info.Uses[id].(*types.Var); ok {
					addressed[v]++
				}
			}
		}
		return true
	})
	out := map[*types.Var]bool{}
	for v := range declared {
		if addressed[v] <= 1 {
			out[v] = true
		}
	}
	return out
}

func decision(info *types.Info, body *ast.BlockStmt) (ast.Node, bool) {
	var at ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if at != nil {
			return false
		}
		switch n := n.(type) {
		case *ast.IfStmt:
			if !outcome(info, n.Cond) {
				at = n
			}
		case *ast.ForStmt:
			if n.Cond != nil {
				at = n
			}
		case *ast.SwitchStmt:
			if n.Tag == nil {
				for _, c := range n.Body.List {
					for _, e := range c.(*ast.CaseClause).List {
						if !outcome(info, e) && at == nil {
							at = c
						}
					}
				}
			} else if !plain(n.Tag) {
				at = n
			}
		}
		return true
	})
	return at, at != nil
}

func plain(e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		return plain(x.X)
	}
	return false
}

func outcome(info *types.Info, e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.UnaryExpr:
		return x.Op == token.NOT && outcome(info, x.X)
	case *ast.BinaryExpr:
		switch x.Op {
		case token.LAND, token.LOR:
			return outcome(info, x.X) && outcome(info, x.Y)
		case token.EQL, token.NEQ:
			return isNil(info, x.X) || isNil(info, x.Y)
		default:
			return false
		}
	case *ast.Ident, *ast.SelectorExpr:
		return plain(x) && types.Identical(info.TypeOf(x).Underlying(), types.Typ[types.Bool])
	case *ast.CallExpr:
		if fn, ok := typeutil.Callee(info, x).(*types.Func); ok {
			n := fn.FullName()
			return n == "errors.Is" || n == "errors.As"
		}
	}
	return false
}

func isNil(info *types.Info, e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && info.Uses[id] == types.Universe.Lookup("nil")
}

func text(e ast.Expr) string {
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return text(x.X) + "." + x.Sel.Name
	case *ast.IndexExpr:
		return text(x.X) + "[…]"
	case *ast.StarExpr:
		return "*" + text(x.X)
	case *ast.UnaryExpr:
		return x.Op.String() + text(x.X)
	case *ast.CallExpr:
		return text(x.Fun) + "(…)"
	}
	return "a value"
}

func (p *pkgState) methodsChange(t types.Type, only map[string]bool) bool {
	if types.IsInterface(t) {
		return false
	}
	ms := types.NewMethodSet(t)
	for sel := range ms.Methods() {
		if only != nil && !only[sel.Obj().Name()] {
			continue
		}
		if fn, ok := sel.Obj().(*types.Func); ok && p.funcSummary(fn.Origin()).MutParams&1 != 0 {
			return true
		}
	}
	return false
}

func runs(fn *types.Func, i int) map[string]bool {
	if _, ok := callsParams[fn.FullName()]; !ok {
		return nil
	}
	sig := fn.Signature()
	if sig.Recv() != nil {
		i--
	}
	if i >= 0 && i < sig.Params().Len() && callableType(sig.Params().At(i).Type()) {
		return nil
	}
	return reflected
}

func pkgPath(fn *types.Func) string {
	if fn.Pkg() == nil {
		return ""
	}
	return fn.Pkg().Path()
}

func global(info *types.Info, e ast.Expr) bool {
	switch x := ast.Unparen(e).(type) {
	case *ast.UnaryExpr:
		return global(info, x.X)
	case *ast.SelectorExpr:
		if v, ok := info.Uses[x.Sel].(*types.Var); ok && !v.IsField() {
			return v.Parent() == v.Pkg().Scope()
		}
		return global(info, x.X)
	case *ast.IndexExpr:
		return global(info, x.X)
	case *ast.SliceExpr:
		return global(info, x.X)
	case *ast.StarExpr:
		return global(info, x.X)
	case *ast.Ident:
		v, ok := info.Uses[x].(*types.Var)
		return ok && v.Pkg() != nil && v.Parent() == v.Pkg().Scope()
	}
	return false
}

func interfaceParam(fn *types.Func, i int) bool {
	sig := fn.Signature()
	if sig.Recv() != nil {
		if i == 0 {
			return types.IsInterface(sig.Recv().Type())
		}
		i--
	}
	params := sig.Params()
	if params.Len() == 0 {
		return false
	}
	if i >= params.Len() {
		i = params.Len() - 1
	}
	t := params.At(i).Type()
	if s, ok := t.(*types.Slice); ok && sig.Variadic() && i == params.Len()-1 {
		t = s.Elem()
	}
	return types.IsInterface(t)
}

func wrapped(info *types.Info, fn *types.Func, i int, a ast.Expr) bool {
	params := fn.Signature().Params()
	if i >= params.Len() || !emptyInterface(params.At(i).Type()) {
		return false
	}
	_, ok := info.TypeOf(a).Underlying().(*types.Pointer)
	return ok
}

func (p *pkgState) invokeWrites(m *types.Func) uint64 {
	if m.Exported() || m.Pkg() == nil {
		return contractWrites(m)
	}
	var bits uint64
	scope := m.Pkg().Scope()
	for _, n := range scope.Names() {
		named, ok := scope.Lookup(n).Type().(*types.Named)
		if !ok || types.IsInterface(named) {
			continue
		}
		for impl := range named.Methods() {
			if impl.Name() == m.Name() {
				bits |= p.funcSummary(impl).MutParams >> 1
			}
		}
	}
	return bits & contractWrites(m)
}
