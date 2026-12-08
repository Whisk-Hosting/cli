package purity

import (
	"cmp"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ssa"
)

type pkgState struct {
	pass      *analysis.Pass
	ssaPkg    *ssa.Package
	local     map[*ssa.Function]Summary
	byObj     map[*types.Func]*ssa.Function
	mutable   map[*ssa.Global]bool
	taint     map[*ssa.Global]globalFact
	synth     map[*ssa.Function]*Summary
	zero      map[*types.Var]bool
	built     map[*types.Var]bool
	points    map[*ssa.Global][]*ssa.Global
	changes   changes
	scope     bool
	scrambled map[token.Pos]bool
}

func (p *pkgState) infer(funcs []*ssa.Function) {
	for range 64 {
		changed := false
		for _, fn := range funcs {
			s := p.summarize(fn)
			old, ok := p.local[fn]
			if !ok || !equal(&old, &s) {
				p.local[fn] = s
				changed = true
			}
		}
		if !changed {
			return
		}
	}
}

func isInit(fn *ssa.Function) bool {
	return fn.Synthetic == "package initializer" || (fn.Signature.Recv() == nil && fn.Parent() == nil &&
		len(fn.Name()) > 4 && fn.Name()[:5] == "init#")
}

func (p *pkgState) summaryOf(callee *ssa.Function) Summary {
	if o := callee.Origin(); o != nil {
		callee = o
	}
	if s, ok := p.local[callee]; ok {
		return s
	}
	obj, _ := callee.Object().(*types.Func)
	if obj == nil || callee.Pkg == p.ssaPkg {
		if callee.Synthetic != "" && len(callee.Blocks) > 0 {
			return p.synthetic(callee)
		}
		if obj == nil {
			return Summary{}
		}
	}
	if callee.Pkg == p.ssaPkg {
		return Summary{}
	}
	return p.imported(obj)
}

func (p *pkgState) imported(obj *types.Func) Summary {
	obj = obj.Origin()
	if obj.Pkg() != nil {
		if e, ok := primitiveOf(obj.Pkg().Path()); ok {
			return adjust(obj, Summary{Effects: e, Witness: obj.FullName(), MutParams: primitiveWrites(obj) | reflectWrites(obj),
				CallParams: callable(obj), AliasParams: reflectAliases(obj)})
		}
	}
	if fn, ok := p.byObj[obj]; ok {
		return p.local[fn]
	}
	var f funcFact
	if p.pass.ImportObjectFact(obj, &f) {
		return f.S
	}
	return adjust(obj, bodiless(obj))
}

func (p *pkgState) synthetic(fn *ssa.Function) Summary {
	if s, ok := p.synth[fn]; ok {
		if s == nil {
			return Summary{}
		}
		return *s
	}
	p.synth[fn] = nil
	s := p.summarize(fn)
	p.synth[fn] = &s
	return s
}

func (p *pkgState) globalRead(g *ssa.Global) (Effect, string) {
	if g.Pkg == p.ssaPkg {
		t := p.taint[g]
		if p.mutable[g] {
			return GlobalRead | t.Taint, "reads " + g.Name()
		}
		return t.Taint, t.Witness
	}
	obj, _ := g.Object().(*types.Var)
	if obj == nil {
		return 0, ""
	}
	if obj.Pkg() != nil {
		if e, ok := primitiveOf(obj.Pkg().Path()); ok {
			return e, "reads " + obj.Pkg().Name() + "." + obj.Name()
		}
	}
	if e, ok := effectGlobals[obj.Pkg().Path()+"."+obj.Name()]; ok {
		return e, "reads " + obj.Pkg().Name() + "." + obj.Name()
	}
	var f globalFact
	if !p.pass.ImportObjectFact(obj, &f) {
		return 0, ""
	}
	name := obj.Pkg().Name() + "." + obj.Name()
	if f.Mutable {
		return GlobalRead | f.Taint, "reads " + name
	}
	return f.Taint, chain("reads "+name, f.Witness)
}

type root struct {
	vars    uint64
	globals []*ssa.Global
	unknown bool
}

func (r root) union(o root) root {
	out := root{vars: r.vars | o.vars, unknown: r.unknown || o.unknown}
	out.globals = append(append(out.globals, r.globals...), o.globals...)
	return out
}

type walker struct {
	p       *pkgState
	fn      *ssa.Function
	s       Summary
	roots   map[ssa.Value]root
	visit   map[ssa.Value]bool
	busy    map[ssa.Value]bool
	holding map[calling]bool
	only    map[string]bool
	looking map[ssa.Value]bool
	inside  map[types.Type]bool
	insides map[insideKey]shownText
	init    bool
}

type insideKey struct {
	v     ssa.Value
	depth int
}

type shownText struct {
	e   Effect
	why string
}

func (p *pkgState) summarize(fn *ssa.Function) Summary {
	if len(fn.Blocks) == 0 {
		if obj, ok := fn.Object().(*types.Func); ok {
			return adjust(obj, bodiless(obj))
		}
		return Summary{Effects: Dynamic, Witness: "calls " + fn.Name() + ", which has no body"}
	}
	w := &walker{p: p, fn: fn, roots: map[ssa.Value]root{}, visit: map[ssa.Value]bool{},
		busy: map[ssa.Value]bool{}, holding: map[calling]bool{}, looking: map[ssa.Value]bool{}, inside: map[types.Type]bool{},
		insides: map[insideKey]shownText{}, init: isInit(fn)}
	for _, b := range fn.Blocks {
		for _, ins := range b.Instrs {
			w.instr(ins)
		}
	}
	for _, b := range fn.Blocks {
		ret, ok := b.Instrs[len(b.Instrs)-1].(*ssa.Return)
		if !ok {
			continue
		}
		for _, v := range ret.Results {
			if pointers(v.Type()) {
				r := w.deep(v, 8)
				w.s.AliasParams |= r.vars & (1<<32 - 1)
				w.s.AliasOther = w.s.AliasOther || r.unknown || len(r.globals) > 0 || r.vars>>32 != 0
				w.s.AliasGlobals = names(w.s.AliasGlobals, globalNames(r.globals))
				w.s.AliasSentinels = names(w.s.AliasSentinels, globalNames(slices.DeleteFunc(slices.Clone(r.globals), notSentinel)))
			}
			if _, isFunc := v.Type().Underlying().(*types.Signature); isFunc {
				r := w.returned(v)
				w.s.Result = join(w.s.Result, &r)
			}
			if types.IsInterface(v.Type()) {
				e, why, params := w.shown(v)
				w.s.Shown |= e
				w.s.ShownWitness = cmp.Or(w.s.ShownWitness, why)
				w.s.ShownParams |= params
				if ok, why := w.scrambles(v); ok {
					w.s.Scrambles = true
					w.s.ScramblesWitness = cmp.Or(w.s.ScramblesWitness, why)
				}
			}
		}
	}
	if obj, ok := fn.Object().(*types.Func); ok && fn.Parent() == nil {
		return adjust(obj, w.s)
	}
	return w.s
}

func (w *walker) add(e Effect, witness string) {
	if e == 0 {
		return
	}
	if rank(e) < rank(w.s.Effects) {
		w.s.Witness = witness
	}
	w.s.Effects |= e
}

func (w *walker) mutate(r root) {
	w.s.MutParams |= r.vars
	for _, g := range r.globals {
		if w.init && g.Pkg == w.p.ssaPkg {
			continue
		}
		if g.Pkg == w.p.ssaPkg && !w.test() {
			w.p.mutable[g] = true
		}
		w.add(GlobalWrite, "writes "+g.Name())
	}
	if r.unknown {
		w.add(Outside, "writes memory it reached through a call it cannot see into")
	}
}

func (w *walker) instr(ins ssa.Instruction) {
	switch i := ins.(type) {
	case *ssa.Store:
		r := w.root(i.Addr)
		if w.init {
			w.initialise(r, i.Val)
		}
		w.mutate(r)
	case *ssa.MapUpdate:
		r := w.root(i.Map)
		if w.init {
			w.initialise(r, i.Key)
			w.initialise(r, i.Value)
		}
		w.mutate(r)
	case *ssa.Send:
		w.add(Concurrency, "sends on a channel")
	case *ssa.Select:
		w.add(Concurrency, "waits in a select")
	case *ssa.Go:
		w.add(Concurrency, "starts a goroutine")
		w.call(i.Common())
	case *ssa.Defer:
		w.call(i.Common())
	case *ssa.Call:
		if (unixTime[qualified(i.Common())] && zoneBlind(i)) || zonelessParse(i.Common()) {
			return
		}
		w.call(i.Common())
	case *ssa.UnOp:
		w.unop(i)
	case *ssa.Convert:
		w.convert(i)
	case *ssa.Range:
		if isMap(i.X.Type()) && (orderEscapes(i) || returnsDiffer(i)) {
			w.add(Order, "ranges over a map")
		}
	case *ssa.MakeClosure:
		if onlyReturned(i) {
			return
		}
		w.closure(i)
	}
}

func (w *walker) initialise(r root, val ssa.Value) {
	e, why := w.produced(val)
	for _, g := range r.globals {
		if g.Pkg != w.p.ssaPkg {
			continue
		}
		for _, to := range w.deep(val, 4).globals {
			if !slices.Contains(w.p.points[g], to) {
				w.p.points[g] = append(w.p.points[g], to)
			}
		}
		if e == 0 {
			continue
		}
		t := w.p.taint[g]
		if t.Taint == 0 {
			t.Witness = why
		}
		t.Taint |= e
		w.p.taint[g] = t
	}
}

func (w *walker) convert(i *ssa.Convert) {
	switch {
	case unsafePointer(i.X.Type()) && !pointers(i.Type()) && !backToPointer(i):
		w.add(Random, "reads a memory address")
	case unsafePointer(i.Type()) && !pointers(i.X.Type()) && origins(i.X) == nil:
		w.add(Unsafe, "makes a pointer from an integer")
	}
}

func backToPointer(v ssa.Value) bool {
	refs := v.Referrers()
	if refs == nil || len(*refs) == 0 {
		return false
	}
	for _, r := range *refs {
		switch x := r.(type) {
		case *ssa.Convert:
			if !unsafePointer(x.Type()) {
				return false
			}
		case *ssa.BinOp:
			if !backToPointer(x) {
				return false
			}
		case *ssa.DebugRef:
		default:
			return false
		}
	}
	return true
}

func origins(v ssa.Value) []ssa.Value {
	switch x := v.(type) {
	case *ssa.Convert:
		if unsafePointer(x.X.Type()) {
			return []ssa.Value{x.X}
		}
	case *ssa.BinOp:
		a, b := origins(x.X), origins(x.Y)
		if a == nil && b == nil {
			return nil
		}
		return append(a, b...)
	}
	return nil
}

func unsafePointer(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.UnsafePointer
}

func (w *walker) unop(i *ssa.UnOp) {
	switch i.Op {
	case token.ARROW:
		w.add(Concurrency, "receives from a channel")
	case token.MUL:
		for _, g := range w.root(i.X).globals {
			e, why := w.p.globalRead(g)
			w.add(e, why)
		}
	default:
	}
}

func onlyReturned(v ssa.Value) bool {
	refs := v.Referrers()
	if refs == nil || len(*refs) == 0 {
		return false
	}
	for _, r := range *refs {
		switch x := r.(type) {
		case *ssa.Return:
		case *ssa.ChangeType:
			if !onlyReturned(x) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (w *walker) closure(mc *ssa.MakeClosure) {
	fn := mc.Fn.(*ssa.Function)
	s := w.p.summaryOf(fn)
	w.add(s.Effects, s.Witness)
	for j, b := range mc.Bindings {
		bit := uint64(1) << (32 + j)
		if s.MutParams&bit != 0 {
			w.mutate(w.root(b))
		}
		if s.CallParams&bit != 0 {
			w.callValue(b, "")
		}
	}
}

func (w *walker) returned(v ssa.Value) Summary {
	if w.busy[v] {
		return Summary{}
	}
	w.busy[v] = true
	defer delete(w.busy, v)
	switch v := v.(type) {
	case *ssa.ChangeType:
		return w.returned(v.X)
	case *ssa.MakeClosure:
		fn := v.Fn.(*ssa.Function)
		s := w.p.summaryOf(fn)
		out := Summary{Effects: s.Effects, Witness: s.Witness, AliasOther: s.AliasOther || s.AliasParams != 0, Result: s.Result}
		for j, b := range v.Bindings {
			bit := uint64(1) << (32 + j)
			if s.MutParams&bit != 0 {
				r := w.root(b)
				out.MutParams |= r.vars
				if len(r.globals) > 0 || r.unknown {
					out.Effects |= Outside
				}
			}
			if s.CallParams&bit != 0 {
				r := w.root(b)
				if r.vars != 0 && len(r.globals) == 0 && !r.unknown {
					out.CallParams |= r.vars
				} else if inner, ok := w.funcValue(b); ok {
					out.Effects |= inner.Effects
				} else {
					out.Effects |= Dynamic
				}
			}
		}
		return out
	case *ssa.Function:
		return w.p.summaryOf(v)
	case *ssa.Phi:
		var out *Summary
		for _, e := range v.Edges {
			r := w.returned(e)
			out = join(out, &r)
		}
		if out == nil {
			return Summary{}
		}
		return *out
	case *ssa.Call:
		if s, ok := w.funcValue(v); ok {
			return s
		}
	case *ssa.Parameter:
		return Summary{CallParams: w.root(v).vars}
	}
	return Summary{Effects: Dynamic, Witness: "returns a function it cannot see into"}
}

func (w *walker) shown(v ssa.Value) (Effect, string, uint64) {
	if w.busy[v] {
		return 0, "", 0
	}
	w.busy[v] = true
	defer delete(w.busy, v)
	switch v := v.(type) {
	case *ssa.MakeInterface:
		return w.trustedMethods(v.X)
	case *ssa.ChangeInterface:
		return w.shown(v.X)
	case *ssa.Phi:
		var e Effect
		why := ""
		var params uint64
		for _, x := range v.Edges {
			xe, xwhy, xp := w.shown(x)
			e |= xe
			why = cmp.Or(why, xwhy)
			params |= xp
		}
		return e, why, params
	case *ssa.Extract:
		return w.shown(v.Tuple)
	case *ssa.Call:
		if callee := v.Call.StaticCallee(); callee != nil {
			s := w.p.summaryOf(callee)
			e, why, params := w.through(s.ShownParams, v.Call.Args, name(callee))
			return s.Shown | e, cmp.Or(chain(name(callee), s.ShownWitness), why), params
		}
	}
	return 0, "", 0
}

func (w *walker) invokeArgs(c *ssa.CallCommon) {
	writes := w.p.invokeWrites(c.Method)
	for i, a := range c.Args {
		if i < 32 && writes&(1<<i) != 0 {
			w.mutate(w.root(a))
		}
		if mi, ok := a.(*ssa.MakeInterface); ok && wrapsPointer(mi) {
			w.mutate(w.root(mi.X))
		}
	}
	if !writerContract(c.Method.Name(), c.Method.Signature()) || len(c.Args) != 1 {
		return
	}
	if ok, _ := w.scrambles(c.Value); ok {
		w.mutate(w.root(c.Args[0]))
		w.p.scrambled[c.Pos()] = true
	}
}

func (w *walker) scrambles(v ssa.Value) (bool, string) {
	if w.busy[v] {
		return false, ""
	}
	w.busy[v] = true
	defer delete(w.busy, v)
	switch v := v.(type) {
	case *ssa.MakeInterface:
		return w.writeChanges(v.X.Type())
	case *ssa.ChangeInterface:
		return w.scrambles(v.X)
	case *ssa.Phi:
		for _, x := range v.Edges {
			if ok, why := w.scrambles(x); ok {
				return true, why
			}
		}
	case *ssa.Extract:
		return w.scrambles(v.Tuple)
	case *ssa.Call:
		if callee := v.Call.StaticCallee(); callee != nil {
			if s := w.p.summaryOf(callee); s.Scrambles {
				return true, chain(name(callee), s.ScramblesWitness)
			}
		}
	}
	return false, ""
}

func (w *walker) writeChanges(t types.Type) (bool, string) {
	if types.IsInterface(t) {
		return false, ""
	}
	for sel := range w.fn.Prog.MethodSets.MethodSet(t).Methods() {
		if !writerContract(sel.Obj().Name(), sel.Obj().Type().(*types.Signature)) {
			continue
		}
		if m := w.fn.Prog.MethodValue(sel); m != nil && w.p.summaryOf(m).MutParams&2 != 0 {
			return true, name(m) + " changes the bytes it is given"
		}
	}
	return false, ""
}

func wrapsPointer(mi *ssa.MakeInterface) bool {
	_, ok := mi.X.Type().Underlying().(*types.Pointer)
	return ok && emptyInterface(mi.Type())
}

func emptyInterface(t types.Type) bool {
	i, ok := t.Underlying().(*types.Interface)
	return ok && i.NumMethods() == 0
}

func (w *walker) through(bits uint64, args []ssa.Value, via string) (Effect, string, uint64) {
	var e Effect
	why := ""
	var params uint64
	for i, a := range args {
		if i >= 32 || bits&(1<<i) == 0 {
			continue
		}
		held, known := w.callables(a)
		if !known {
			e |= Dynamic
			why = cmp.Or(why, chain(via, "calls what it holds, which the linter cannot see"))
		}
		for _, h := range append([]ssa.Value{a}, held...) {
			if r := w.root(h); r.vars != 0 && len(r.globals) == 0 && !r.unknown {
				params |= r.vars
				continue
			}
			if _, isFunc := h.Type().Underlying().(*types.Signature); !isFunc {
				continue
			}
			s, ok := w.funcValue(h)
			if !ok {
				e |= Dynamic
				continue
			}
			e |= s.Effects
			why = cmp.Or(why, chain(via, s.Witness))
		}
	}
	return e, why, params
}

func (w *walker) shownInside(v ssa.Value, depth int) (Effect, string) {
	if depth == 0 {
		return 0, ""
	}
	k := insideKey{v, depth}
	if r, ok := w.insides[k]; ok {
		return r.e, r.why
	}
	e, why := w.shownWithin(v, depth)
	w.insides[k] = shownText{e, why}
	return e, why
}

func (w *walker) shownWithin(v ssa.Value, depth int) (Effect, string) {
	var e Effect
	why := ""
	held, _ := w.callables(v)
	for _, h := range distinct(held) {
		if types.IsInterface(h.Type()) {
			he, hwhy, _ := w.shown(h)
			e |= he
			why = cmp.Or(why, hwhy)
		}
		if mi, ok := h.(*ssa.MakeInterface); ok {
			h = mi.X
		}
		ie, iwhy := w.shownInside(h, depth-1)
		e |= ie
		why = cmp.Or(why, iwhy)
	}
	return e, why
}

func (w *walker) trustedMethods(x ssa.Value) (Effect, string, uint64) {
	t := x.Type()
	if types.IsInterface(t) {
		return 0, "", 0
	}
	var e Effect
	why := ""
	var params uint64
	ms := w.fn.Prog.MethodSets.MethodSet(t)
	for sel := range ms.Methods() {
		if !trusted[sel.Obj().Name()] {
			continue
		}
		if m := w.fn.Prog.MethodValue(sel); m != nil {
			s := w.p.summaryOf(m)
			e |= s.Effects
			why = cmp.Or(why, chain(name(m), s.Witness))
			he, hwhy, hp := w.through(s.CallParams&1, []ssa.Value{x}, name(m))
			e |= he
			why = cmp.Or(why, hwhy)
			params |= hp
		}
	}
	return e, why, params
}

func (w *walker) call(c *ssa.CallCommon) {
	if c.IsInvoke() {
		if mi, ok := c.Value.(*ssa.MakeInterface); ok && !types.IsInterface(mi.X.Type()) {
			if m := w.fn.Prog.LookupMethod(mi.X.Type(), c.Method.Pkg(), c.Method.Name()); m != nil {
				s := w.p.summaryOf(m)
				w.add(s.Effects, chain(name(m), s.Witness))
				args := append([]ssa.Value{mi.X}, c.Args...)
				w.mapArgs(s, &ssa.CallCommon{Value: m, Args: args}, name(m))
				return
			}
		}
		w.invokeArgs(c)
		r := w.root(c.Value)
		switch {
		case trusted[c.Method.Name()]:
			e, why, params := w.shown(c.Value)
			w.add(e, chain(c.Method.Name(), why))
			w.s.CallParams |= params
		case r.vars != 0 && len(r.globals) == 0 && !r.unknown:
			w.s.CallParams |= r.vars
		default:
			w.add(Dynamic, "calls "+c.Method.Name()+" through an interface")
		}
		return
	}
	if b, ok := c.Value.(*ssa.Builtin); ok {
		w.builtin(b, c.Args)
		return
	}
	if callee := c.StaticCallee(); callee != nil {
		s := w.p.summaryOf(callee)
		w.apply(s, c, name(callee))
		if printers[qualified(c)] && len(c.Args) > 0 && w.printsAddress(c.Args[len(c.Args)-1], verbP(c)) {
			w.add(Random, chain(name(callee), "prints the address of a value"))
		}
		if printers[qualified(c)] && len(c.Args) > 0 {
			e, why := w.shownInside(c.Args[len(c.Args)-1], 4)
			w.add(e, chain(name(callee), why))
		}
		if mc, ok := c.Value.(*ssa.MakeClosure); ok {
			w.closure(mc)
		}
		return
	}
	w.callValue(c.Value, "")
	if s, ok := w.funcValue(c.Value); ok {
		w.mapArgs(s, c, "")
	}
}

func name(fn *ssa.Function) string {
	if o := fn.Origin(); o != nil {
		fn = o
	}
	if obj, ok := fn.Object().(*types.Func); ok {
		if obj.Pkg() != nil {
			if recv := obj.Signature().Recv(); recv != nil {
				t := recv.Type()
				if p, ok := t.(*types.Pointer); ok {
					t = p.Elem()
				}
				if n, ok := t.(*types.Named); ok {
					return obj.Pkg().Name() + "." + n.Obj().Name() + "." + obj.Name()
				}
			}
			return obj.Pkg().Name() + "." + obj.Name()
		}
	}
	return fn.Name()
}

func (w *walker) apply(s Summary, c *ssa.CallCommon, callee string) {
	w.add(s.Effects, chain(callee, s.Witness))
	w.mapArgs(s, c, callee)
}

func (w *walker) mapArgs(s Summary, c *ssa.CallCommon, callee string) {
	for i, a := range c.Args {
		if i >= 32 {
			break
		}
		bit := uint64(1) << i
		if s.MutParams&bit != 0 {
			w.mutate(w.root(a))
		}
		if s.CallParams&bit != 0 {
			before := w.s.Effects
			if _, ok := callsParams[qualified(c)]; ok && !callableType(paramType(c, i)) {
				w.only = reflected
			}
			w.callValue(a, callee)
			w.only = nil
			if before&Order == 0 && orderFree(c) {
				w.s.Effects &^= Order
			}
		}
	}
}

func qualified(c *ssa.CallCommon) string {
	if callee := c.StaticCallee(); callee != nil {
		if o := callee.Origin(); o != nil {
			callee = o
		}
		if obj, ok := callee.Object().(*types.Func); ok {
			return obj.FullName()
		}
	}
	return ""
}

func paramType(c *ssa.CallCommon, i int) types.Type {
	sig := c.Signature()
	if sig.Recv() != nil {
		if i == 0 {
			return sig.Recv().Type()
		}
		i--
	}
	if i >= sig.Params().Len() {
		return types.NewInterfaceType(nil, nil)
	}
	return sig.Params().At(i).Type()
}

type calling struct {
	v      ssa.Value
	narrow bool
}

func (w *walker) callValue(v ssa.Value, via string) {
	key := calling{v, w.only != nil}
	if w.holding[key] {
		return
	}
	w.holding[key] = true
	r := w.root(v)
	if r.vars != 0 && len(r.globals) == 0 && !r.unknown {
		w.s.CallParams |= r.vars
		return
	}
	if _, isFunc := v.Type().Underlying().(*types.Signature); isFunc {
		s, ok := w.funcValue(v)
		if !ok {
			w.add(Dynamic, chain(via, "calls a function value it cannot see into"))
			return
		}
		w.add(s.Effects, chain(via, s.Witness))
		if s.MutParams != 0 {
			w.add(Outside, chain(via, "a function it is given changes its arguments"))
		}
		return
	}
	held, known := w.callables(v)
	if len(held) == 0 || !types.IsInterface(v.Type()) {
		w.methods(v, via, known)
	}
	for _, h := range held {
		w.callValue(h, via)
	}
}

func (w *walker) callables(v ssa.Value) ([]ssa.Value, bool) {
	if w.looking[v] {
		return nil, true
	}
	w.looking[v] = true
	defer delete(w.looking, v)
	switch x := v.(type) {
	case *ssa.MakeInterface:
		return []ssa.Value{x.X}, true
	case *ssa.ChangeType:
		return []ssa.Value{x.X}, true
	case *ssa.ChangeInterface:
		return []ssa.Value{x.X}, true
	case *ssa.Slice:
		return w.callables(x.X)
	case *ssa.Alloc:
		return w.held(x), true
	case *ssa.Phi:
		var out []ssa.Value
		known := true
		for _, e := range x.Edges {
			h, k := w.callables(e)
			out = append(out, h...)
			known = known && k
		}
		return out, known
	case *ssa.UnOp:
		if x.Op == token.MUL {
			if a, ok := base(x.X).(*ssa.Alloc); ok {
				return w.held(a), true
			}
		}
	case *ssa.Call:
		if x.Call.IsInvoke() {
			return nil, false
		}
		callee := x.Call.StaticCallee()
		if callee == nil {
			return nil, false
		}
		s := w.p.summaryOf(callee)
		var out []ssa.Value
		for i, a := range x.Call.Args {
			if i < 32 && s.AliasParams&(1<<i) != 0 {
				out = append(out, a)
			}
		}
		return out, !s.AliasOther
	case *ssa.Const, *ssa.Function, *ssa.MakeClosure, *ssa.MakeMap, *ssa.MakeSlice, *ssa.MakeChan:
		return nil, true
	}
	return nil, false
}

func (w *walker) held(a *ssa.Alloc) []ssa.Value {
	var out []ssa.Value
	var visit func(addr ssa.Value)
	visit = func(addr ssa.Value) {
		refs := addr.Referrers()
		if refs == nil {
			return
		}
		for _, ref := range *refs {
			switch x := ref.(type) {
			case *ssa.Store:
				if x.Addr == addr {
					out = append(out, x.Val)
				}
			case *ssa.FieldAddr:
				visit(x)
			case *ssa.IndexAddr:
				visit(x)
			}
		}
	}
	visit(a)
	return out
}

func (w *walker) printsAddress(args ssa.Value, p bool) bool {
	held, _ := w.callables(args)
	for _, h := range held {
		x := h
		if mi, ok := h.(*ssa.MakeInterface); ok {
			x = mi.X
		}
		if addressed(x.Type()) || (p && refers(x.Type())) || nestedAddress(x.Type(), map[types.Type]bool{}) {
			return true
		}
	}
	return false
}

func nestedAddress(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] || stringer(t) {
		return false
	}
	seen[t] = true
	inner := components(t)
	if s, ok := t.Underlying().(*types.Struct); ok {
		inner = nil
		for f := range s.Fields() {
			inner = append(inner, f.Type())
		}
	}
	return slices.ContainsFunc(inner, func(c types.Type) bool {
		return (!stringer(c) && refers(c)) || nestedAddress(c, seen)
	})
}

func stringer(t types.Type) bool {
	return types.NewMethodSet(t).Lookup(nil, "String") != nil || types.NewMethodSet(t).Lookup(nil, "Error") != nil
}

func verbP(c *ssa.CallCommon) bool {
	if !strings.HasSuffix(qualified(c), "f") || len(c.Args) < 2 {
		return false
	}
	k, ok := c.Args[len(c.Args)-2].(*ssa.Const)
	if !ok || k.Value == nil || k.Value.Kind() != constant.String {
		return true
	}
	return slices.Contains(verbs(constant.StringVal(k.Value)), 'p')
}

func verbs(format string) []rune {
	_, rest, found := strings.Cut(format, "%")
	if !found {
		return nil
	}
	i := strings.IndexFunc(rest, func(r rune) bool { return !strings.ContainsRune("+-# 0123456789.*[]", r) })
	if i < 0 {
		return nil
	}
	verb := []rune(rest[i:])[0]
	return append([]rune{verb}, verbs(rest[i+len(string(verb)):])...)
}

func refers(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map, *types.Chan, *types.Signature:
		return true
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	}
	return false
}

func addressed(t types.Type) bool {
	if types.NewMethodSet(t).Lookup(nil, "String") != nil || types.NewMethodSet(t).Lookup(nil, "Error") != nil {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		switch u.Elem().Underlying().(type) {
		case *types.Struct, *types.Array, *types.Slice, *types.Map:
			return false
		}
		return true
	case *types.Chan, *types.Signature:
		return true
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	}
	return false
}

func (w *walker) methods(v ssa.Value, via string, known bool) {
	for {
		mi, ok := v.(*ssa.MakeInterface)
		if !ok {
			break
		}
		v = mi.X
	}
	t := v.Type()
	if types.IsInterface(t) {
		iface := t.Underlying().(*types.Interface)
		for m := range iface.Methods() {
			if !trusted[m.Name()] {
				w.add(Dynamic, chain(via, "calls "+m.Name()+" through an interface"))
				return
			}
		}
		return
	}
	w.inner(t, via)
	ms := w.fn.Prog.MethodSets.MethodSet(t)
	for sel := range ms.Methods() {
		if w.only != nil && !w.only[sel.Obj().Name()] {
			continue
		}
		m := w.fn.Prog.MethodValue(sel)
		if m == nil {
			continue
		}
		s := w.p.summaryOf(m)
		w.add(s.Effects, chain(via, chain(name(m), s.Witness)))
		if s.MutParams&1 != 0 {
			w.mutate(w.root(v))
		}
		if s.CallParams&1 != 0 && !known {
			w.add(Dynamic, chain(via, chain(name(m), "calls what it holds, which the linter cannot see")))
		}
	}
}

var reflected = map[string]bool{
	"MarshalJSON": true, "MarshalText": true, "AppendText": true, "String": true, "Error": true,
	"Format": true, "GoString": true, "Is": true, "As": true, "Unwrap": true, "UnmarshalJSON": true,
	"UnmarshalText": true,
}

func (w *walker) inner(t types.Type, via string) {
	if w.inside[t] {
		return
	}
	w.inside[t] = true
	for _, c := range components(t) {
		w.reflectedMethods(c, via)
		w.inner(c, via)
	}
}

func components(t types.Type) []types.Type {
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		return []types.Type{u.Elem()}
	case *types.Slice:
		return []types.Type{u.Elem()}
	case *types.Array:
		return []types.Type{u.Elem()}
	case *types.Map:
		return []types.Type{u.Key(), u.Elem()}
	case *types.Struct:
		var out []types.Type
		for f := range u.Fields() {
			if f.Exported() || f.Embedded() {
				out = append(out, f.Type())
			}
		}
		return out
	}
	return nil
}

func (w *walker) reflectedMethods(t types.Type, via string) {
	if types.IsInterface(t) {
		return
	}
	for _, mt := range []types.Type{t, types.NewPointer(t)} {
		if _, isPtr := t.Underlying().(*types.Pointer); isPtr && mt != t {
			continue
		}
		ms := w.fn.Prog.MethodSets.MethodSet(mt)
		for sel := range ms.Methods() {
			if !reflected[sel.Obj().Name()] {
				continue
			}
			if m := w.fn.Prog.MethodValue(sel); m != nil {
				s := w.p.summaryOf(m)
				w.add(s.Effects, chain(via, chain(name(m), s.Witness)))
			}
		}
	}
}

func (w *walker) funcValue(v ssa.Value) (Summary, bool) {
	if w.busy[v] {
		return Summary{}, true
	}
	w.busy[v] = true
	defer delete(w.busy, v)
	switch v := v.(type) {
	case *ssa.Function:
		return w.p.summaryOf(v), true
	case *ssa.MakeClosure:
		return w.p.summaryOf(v.Fn.(*ssa.Function)), true
	case *ssa.Call:
		return w.resultValue(v)
	case *ssa.Phi:
		var out *Summary
		for _, e := range v.Edges {
			s, ok := w.funcValue(e)
			if !ok {
				return Summary{}, false
			}
			out = join(out, &s)
		}
		if out == nil {
			return Summary{}, true
		}
		return *out, true
	case *ssa.ChangeType:
		return w.funcValue(v.X)
	case *ssa.Const:
		return Summary{}, true
	}
	return Summary{}, false
}

func (w *walker) resultValue(v *ssa.Call) (Summary, bool) {
	if v.Call.IsInvoke() {
		return Summary{}, false
	}
	callee := v.Call.StaticCallee()
	if callee == nil {
		return Summary{}, false
	}
	s := w.p.summaryOf(callee)
	if s.Result == nil {
		return Summary{}, false
	}
	out := *s.Result
	out.CallParams = 0
	for i, a := range v.Call.Args {
		if i >= 32 || s.Result.CallParams&(1<<i) == 0 {
			continue
		}
		inner, ok := w.passedValue(a)
		if !ok {
			return Summary{}, false
		}
		if rank(inner.Effects) < rank(out.Effects) {
			out.Witness = inner.Witness
		}
		out.Effects |= inner.Effects
	}
	return out, true
}

func (w *walker) passedValue(a ssa.Value) (Summary, bool) {
	r := w.root(a)
	if r.vars != 0 && len(r.globals) == 0 && !r.unknown {
		w.s.CallParams |= r.vars
		return Summary{}, true
	}
	inner, ok := w.funcValue(a)
	if ok {
		return inner, true
	}
	_, isFunc := a.Type().Underlying().(*types.Signature)
	return Summary{}, !isFunc
}

func (w *walker) builtin(b *ssa.Builtin, args []ssa.Value) {
	switch b.Name() {
	case "append", "copy", "clear", "delete":
		if len(args) > 0 {
			w.mutate(w.root(args[0]))
		}
	case "close":
		w.add(Concurrency, "closes a channel")
	case "print", "println":
		w.add(IO, "prints")
	case "recover":
		w.add(Dynamic, "recovers from a panic")
	}
}

func (w *walker) root(v ssa.Value) root {
	if r, ok := w.roots[v]; ok {
		return r
	}
	if w.visit[v] {
		return root{}
	}
	w.visit[v] = true
	r := root{}
	if _, isFunc := v.Type().Underlying().(*types.Signature); isFunc || pointers(v.Type()) {
		r = w.rootOf(v)
	}
	w.roots[v] = r
	return r
}

func (w *walker) param(v ssa.Value) root {
	for i, p := range w.fn.Params {
		if p == v && i < 32 {
			return root{vars: 1 << i}
		}
	}
	for j, f := range w.fn.FreeVars {
		if f == v && j < 32 {
			return root{vars: 1 << (32 + j)}
		}
	}
	return root{unknown: true}
}

func (w *walker) rootOf(v ssa.Value) root {
	switch v := v.(type) {
	case *ssa.Parameter, *ssa.FreeVar:
		return w.param(v)
	case *ssa.Global:
		return root{globals: []*ssa.Global{v}}
	case *ssa.Alloc, *ssa.MakeMap, *ssa.MakeSlice, *ssa.MakeChan, *ssa.MakeClosure, *ssa.Const,
		*ssa.Function, *ssa.Builtin, *ssa.BinOp:
		return root{}
	case *ssa.FieldAddr:
		return w.root(v.X)
	case *ssa.Field:
		return w.root(v.X)
	case *ssa.IndexAddr:
		return w.root(v.X)
	case *ssa.Index:
		return w.root(v.X)
	case *ssa.Slice:
		return w.root(v.X)
	case *ssa.Lookup:
		return w.root(v.X)
	case *ssa.UnOp:
		switch v.Op {
		case token.MUL:
			if b, fields := path(v.X); b != nil {
				if a, ok := b.(*ssa.Alloc); ok {
					return w.stored(a, fields)
				}
				if g, ok := b.(*ssa.Global); ok && g.Pkg == w.p.ssaPkg {
					return w.root(v.X).union(root{globals: w.p.points[g]})
				}
			}
			return w.root(v.X)
		case token.ARROW:
			return root{unknown: true}
		default:
			return root{}
		}
	case *ssa.ChangeType:
		return w.root(v.X)
	case *ssa.Convert:
		if pointers(v.X.Type()) || !unsafePointer(v.Type()) {
			return w.root(v.X)
		}
		from := origins(v.X)
		if from == nil {
			return root{unknown: true}
		}
		var r root
		for _, o := range from {
			r = r.union(w.root(o))
		}
		return r
	case *ssa.MultiConvert:
		return w.root(v.X)
	case *ssa.ChangeInterface:
		return w.root(v.X)
	case *ssa.MakeInterface:
		return w.root(v.X)
	case *ssa.SliceToArrayPointer:
		return w.root(v.X)
	case *ssa.TypeAssert:
		return w.root(v.X)
	case *ssa.Extract:
		return w.root(v.Tuple)
	case *ssa.Next:
		if rg, ok := v.Iter.(*ssa.Range); ok {
			return w.root(rg.X)
		}
		return root{unknown: true}
	case *ssa.Phi:
		var r root
		for _, e := range v.Edges {
			r = r.union(w.root(e))
		}
		return r
	case *ssa.Call:
		return w.callRoot(v)
	}
	return root{unknown: true}
}

func base(addr ssa.Value) ssa.Value {
	b, _ := path(addr)
	return b
}

func path(addr ssa.Value) (ssa.Value, []int) {
	var fields []int
	for {
		switch a := addr.(type) {
		case *ssa.FieldAddr:
			fields = append([]int{a.Field}, fields...)
			addr = a.X
		case *ssa.IndexAddr:
			if _, ok := a.X.Type().Underlying().(*types.Pointer); !ok {
				return addr, fields
			}
			fields = append([]int{-1}, fields...)
			addr = a.X
		default:
			return addr, fields
		}
	}
}

func overlaps(a, b []int) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] && a[i] != -1 && b[i] != -1 {
			return false
		}
	}
	return true
}

func (w *walker) stored(a *ssa.Alloc, fields []int) root {
	var r root
	var visit func(addr ssa.Value, at []int)
	visit = func(addr ssa.Value, at []int) {
		refs := addr.Referrers()
		if refs == nil {
			return
		}
		for _, ref := range *refs {
			switch x := ref.(type) {
			case *ssa.Store:
				if x.Addr == addr && overlaps(at, fields) {
					r = r.union(w.root(x.Val))
				}
			case *ssa.FieldAddr:
				visit(x, append(append([]int{}, at...), x.Field))
			case *ssa.IndexAddr:
				if _, ok := x.X.Type().Underlying().(*types.Pointer); ok {
					visit(x, append(append([]int{}, at...), -1))
				}
			}
		}
	}
	visit(a, nil)
	return r
}

func (w *walker) callRoot(call *ssa.Call) root {
	c := call.Common()
	if c.IsInvoke() {
		return root{unknown: true}
	}
	if b, ok := c.Value.(*ssa.Builtin); ok {
		if b.Name() == "append" && len(c.Args) > 0 {
			return w.root(c.Args[0])
		}
		return root{}
	}
	callee := c.StaticCallee()
	if callee == nil {
		return root{unknown: true}
	}
	s := w.p.summaryOf(callee)
	r := root{unknown: s.AliasOther, globals: w.globalsNamed(s.AliasGlobals)}
	for i, a := range c.Args {
		if i < 32 && s.AliasParams&(1<<i) != 0 {
			r = r.union(w.root(a))
		}
	}
	return r
}

func globalNames(gs []*ssa.Global) []string {
	out := make([]string, 0, len(gs))
	for _, g := range gs {
		out = append(out, g.Pkg.Pkg.Path()+"."+g.Name())
	}
	return out
}

func (w *walker) globalsNamed(names []string) []*ssa.Global {
	var out []*ssa.Global
	for _, n := range names {
		dot := strings.LastIndex(n, ".")
		pkg := w.fn.Prog.ImportedPackage(n[:dot])
		if n[:dot] == w.p.ssaPkg.Pkg.Path() {
			pkg = w.p.ssaPkg
		}
		if pkg == nil {
			continue
		}
		if g, ok := pkg.Members[n[dot+1:]].(*ssa.Global); ok {
			out = append(out, g)
		}
	}
	return out
}

func (w *walker) produced(v ssa.Value) (Effect, string) {
	var e Effect
	why := ""
	seen := map[ssa.Value]bool{}
	var visit func(v ssa.Value)
	visit = func(v ssa.Value) {
		if v == nil || seen[v] {
			return
		}
		seen[v] = true
		ve, vwhy := w.own(v)
		if rank(ve) < rank(e) {
			why = vwhy
		}
		e |= ve
		for _, x := range w.inputs(v) {
			visit(x)
		}
	}
	visit(v)
	return e, why
}

func (w *walker) own(v ssa.Value) (Effect, string) {
	switch x := v.(type) {
	case *ssa.Call:
		if callee := x.Call.StaticCallee(); callee != nil {
			s := w.p.summaryOf(callee)
			return s.Effects, chain(name(callee), s.Witness)
		}
		if _, ok := x.Call.Value.(*ssa.Builtin); !ok {
			return Dynamic, "calls a function value it cannot see into"
		}
	case *ssa.UnOp:
		if g, ok := x.X.(*ssa.Global); ok && x.Op == token.MUL && g.Pkg != w.p.ssaPkg {
			return w.p.globalRead(g)
		}
	}
	return 0, ""
}

func (w *walker) inputs(v ssa.Value) []ssa.Value {
	var out []ssa.Value
	switch x := v.(type) {
	case *ssa.Alloc:
		out = w.held(x)
	case *ssa.MakeMap:
		out = entries(x)
	}
	if ins, ok := v.(ssa.Instruction); ok {
		for _, op := range ins.Operands(nil) {
			out = append(out, *op)
		}
	}
	return out
}

func pointers(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() == types.UnsafePointer
	case *types.Struct:
		for f := range u.Fields() {
			if pointers(f.Type()) {
				return true
			}
		}
		return false
	case *types.Array:
		return pointers(u.Elem())
	case *types.Signature:
		return false
	case *types.Tuple:
		for v := range u.Variables() {
			if pointers(v.Type()) {
				return true
			}
		}
		return false
	}
	return true
}

var sorts = map[string]bool{
	"slices.Sort": true, "slices.Sorted": true, "slices.Max": true, "slices.Min": true,
	"sort.Strings": true, "sort.Ints": true,
}

var byComparator = map[string]bool{
	"slices.SortFunc": true, "slices.SortStableFunc": true, "slices.SortedFunc": true,
	"slices.SortedStableFunc": true, "slices.MaxFunc": true, "slices.MinFunc": true,
}

var totalOrders = map[string]bool{"cmp.Compare": true, "strings.Compare": true, "bytes.Compare": true}

var collects = map[string]bool{"maps.Collect": true, "maps.Insert": true}

func orderFree(c *ssa.CallCommon) bool {
	name := qualified(c)
	switch {
	case sorts[name]:
		return !floats(c)
	case byComparator[name]:
		return !floats(c) && totalOrders[funcName(c.Args[len(c.Args)-1])]
	case collects[name]:
		return funcName(c.Args[len(c.Args)-1]) == "maps.All" || callOf(c.Args[len(c.Args)-1]) == "maps.All"
	}
	return false
}

func floats(c *ssa.CallCommon) bool {
	callee := c.StaticCallee()
	if callee == nil {
		return false
	}
	for _, t := range callee.TypeArgs() {
		if s, ok := t.Underlying().(*types.Slice); ok {
			t = s.Elem()
		}
		if tp, generic := t.(*types.TypeParam); generic && mayFloat(tp) {
			return true
		}
		if b, ok := t.Underlying().(*types.Basic); ok && b.Info()&(types.IsFloat|types.IsComplex) != 0 {
			return true
		}
	}
	return false
}

func mayFloat(tp *types.TypeParam) bool {
	iface, ok := tp.Constraint().Underlying().(*types.Interface)
	if !ok {
		return true
	}
	terms := 0
	for e := range iface.EmbeddedTypes() {
		switch x := e.(type) {
		case *types.Union:
			for term := range x.Terms() {
				terms++
				if b, ok := term.Type().Underlying().(*types.Basic); ok && b.Info()&(types.IsFloat|types.IsComplex) != 0 {
					return true
				}
			}
		case *types.TypeParam:
			return mayFloat(x)
		default:
			if b, ok := x.Underlying().(*types.Basic); ok {
				terms++
				if b.Info()&(types.IsFloat|types.IsComplex) != 0 {
					return true
				}
			} else if inner, ok := x.Underlying().(*types.Interface); ok {
				if mayFloat(types.NewTypeParam(types.NewTypeName(0, nil, "T", nil), inner)) {
					return true
				}
				terms++
			}
		}
	}
	return terms == 0
}

func funcName(v ssa.Value) string {
	fn, ok := v.(*ssa.Function)
	if !ok {
		return ""
	}
	if o := fn.Origin(); o != nil {
		fn = o
	}
	if obj, ok := fn.Object().(*types.Func); ok {
		return obj.FullName()
	}
	return ""
}

func callOf(v ssa.Value) string {
	if call, ok := v.(*ssa.Call); ok {
		return qualified(call.Common())
	}
	return ""
}

func orderEscapes(rg *ssa.Range) bool {
	t := &taint{tainted: map[ssa.Value]bool{}, sorted: map[ssa.Value]bool{}}
	if refs := rg.Referrers(); refs != nil {
		for _, r := range *refs {
			if nx, ok := r.(*ssa.Next); ok {
				t.push(nx)
			}
		}
	}
	for len(t.work) > 0 {
		v := t.work[len(t.work)-1]
		t.work = t.work[:len(t.work)-1]
		if t.tainted[v] {
			continue
		}
		t.tainted[v] = true
		if t.spread(v) {
			return true
		}
	}
	for _, v := range t.returned {
		if !t.sorted[v] {
			return true
		}
	}
	return false
}

type taint struct {
	tainted  map[ssa.Value]bool
	sorted   map[ssa.Value]bool
	returned []ssa.Value
	work     []ssa.Value
}

func (t *taint) push(v ssa.Value) {
	if v != nil && !t.tainted[v] {
		t.work = append(t.work, v)
	}
}

func (t *taint) spread(v ssa.Value) bool {
	refs := v.Referrers()
	if refs == nil {
		return false
	}
	for _, r := range *refs {
		if t.use(v, r) {
			return true
		}
	}
	return false
}

func (t *taint) use(v ssa.Value, r ssa.Instruction) bool {
	switch x := r.(type) {
	case *ssa.Return:
		t.returned = append(t.returned, v)
	case *ssa.Store:
		if x.Val != v {
			return false
		}
		a, ok := base(x.Addr).(*ssa.Alloc)
		if !ok {
			return true
		}
		loads(a, t.push)
	case *ssa.Panic:
		return true
	case *ssa.MapUpdate, *ssa.If, *ssa.DebugRef:
	case *ssa.Call:
		if orderFree(x.Common()) {
			t.sorted[v] = true
			return false
		}
		if b, ok := x.Common().Value.(*ssa.Builtin); ok {
			t.push(x)
			return b.Name() == "copy"
		}
		if x.Common().StaticCallee() == nil {
			return true
		}
		t.push(x)
	case *ssa.BinOp:
		if !commutative(x) {
			t.push(x)
		}
	case ssa.Value:
		t.push(x)
	}
	return false
}

func loads(a *ssa.Alloc, push func(ssa.Value)) {
	var visit func(addr ssa.Value)
	visit = func(addr ssa.Value) {
		refs := addr.Referrers()
		if refs == nil {
			return
		}
		for _, r := range *refs {
			switch x := r.(type) {
			case *ssa.UnOp:
				if x.Op == token.MUL {
					push(x)
				}
			case *ssa.FieldAddr:
				visit(x)
			case *ssa.IndexAddr:
				visit(x)
			case ssa.Value:
				push(x)
			}
		}
	}
	visit(a)
}

func commutative(x *ssa.BinOp) bool {
	b, ok := x.Type().Underlying().(*types.Basic)
	if !ok || b.Info()&types.IsInteger == 0 {
		return false
	}
	switch x.Op {
	case token.ADD, token.MUL, token.AND, token.OR, token.XOR:
		return true
	default:
		return false
	}
}

func (w *walker) test() bool {
	return strings.HasSuffix(w.p.pass.Fset.Position(w.fn.Pos()).Filename, "_test.go")
}

var unixTime = map[string]bool{"time.Unix": true, "time.UnixMilli": true, "time.UnixMicro": true}

var zoneBlindMethods = map[string]bool{
	"UTC": true, "In": true, "Unix": true, "UnixNano": true, "UnixMilli": true, "UnixMicro": true,
	"Equal": true, "Before": true, "After": true, "Sub": true, "Compare": true, "IsZero": true,
	"Add": true, "Truncate": true, "Round": true,
}

func zoneBlindUse(v ssa.Value, seen map[ssa.Value]bool) bool {
	if seen[v] {
		return true
	}
	seen[v] = true
	refs := v.Referrers()
	if refs == nil {
		return true
	}
	for _, r := range *refs {
		c, ok := r.(*ssa.Call)
		if !ok {
			return false
		}
		callee := c.Call.StaticCallee()
		if callee == nil || !zoneBlindMethods[callee.Name()] || len(c.Call.Args) == 0 || c.Call.Args[0] != v {
			return false
		}
		if n := callee.Name(); n == "Add" || n == "Truncate" || n == "Round" {
			if !zoneBlindUse(c, seen) {
				return false
			}
		}
	}
	return true
}

func zonelessParse(c *ssa.CallCommon) bool {
	if qualified(c) != "time.Parse" || len(c.Args) == 0 {
		return false
	}
	k, ok := c.Args[0].(*ssa.Const)
	if !ok || k.Value == nil || k.Value.Kind() != constant.String {
		return false
	}
	layout := constant.StringVal(k.Value)
	return !strings.Contains(layout, "MST") && !strings.Contains(layout, "-07") && !strings.Contains(layout, "Z07")
}

func zoneBlind(c *ssa.Call) bool { return zoneBlindUse(c, map[ssa.Value]bool{}) }

func returnsDiffer(rg *ssa.Range) bool {
	var head *ssa.BasicBlock
	if refs := rg.Referrers(); refs != nil {
		for _, r := range *refs {
			if nx, ok := r.(*ssa.Next); ok {
				head = nx.Block()
			}
		}
	}
	if head == nil || len(head.Succs) == 0 {
		return false
	}
	var rets []*ssa.Return
	seen := map[*ssa.BasicBlock]bool{head: true}
	work := []*ssa.BasicBlock{head.Succs[0]}
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[b] {
			continue
		}
		seen[b] = true
		if r, ok := b.Instrs[len(b.Instrs)-1].(*ssa.Return); ok {
			rets = append(rets, r)
		}
		work = append(work, b.Succs...)
	}
	for _, r := range rets[min(1, len(rets)):] {
		if !sameResults(rets[0], r) {
			return true
		}
	}
	return false
}

func sameResults(a, b *ssa.Return) bool {
	if len(a.Results) != len(b.Results) {
		return false
	}
	for i := range a.Results {
		x, y := a.Results[i], b.Results[i]
		if x == y {
			continue
		}
		cx, ok1 := x.(*ssa.Const)
		cy, ok2 := y.(*ssa.Const)
		if !ok1 || !ok2 || cx.String() != cy.String() {
			return false
		}
	}
	return true
}

func primitiveWrites(obj *types.Func) uint64 {
	switch obj.Pkg().Path() {
	case "sync", "sync/atomic", "internal/sync":
		if readsOnly(obj.Name()) {
			return 0
		}
		return 1
	}
	return 0
}

func readsOnly(name string) bool {
	return name == "Range" || strings.HasPrefix(name, "Load") && !strings.HasPrefix(name, "LoadOr") &&
		!strings.HasPrefix(name, "LoadAnd")
}

func reflective(obj *types.Func) bool {
	return obj.Pkg().Path() == "reflect" || obj.Pkg().Path() == "internal/reflectlite"
}

func reflectAliases(obj *types.Func) uint64 {
	if reflective(obj) {
		return 1
	}
	return 0
}

func reflectWrites(obj *types.Func) uint64 {
	if !reflective(obj) {
		return 0
	}
	if strings.HasPrefix(obj.Name(), "Set") || obj.Name() == "Copy" || obj.Name() == "Swapper" {
		return 1
	}
	return 0
}

func callable(fn *types.Func) uint64 {
	sig := fn.Signature()
	var out uint64
	i := 0
	if sig.Recv() != nil {
		i = 1
	}
	for v := range sig.Params().Variables() {
		if i < 32 && callableType(v.Type()) {
			out |= 1 << i
		}
		i++
	}
	return out
}

func callableType(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Signature:
		return true
	case *types.Interface:
		return u.NumMethods() > 0
	}
	return false
}

func (w *walker) deep(v ssa.Value, depth int) root {
	r := w.root(v)
	if depth == 0 {
		return r
	}
	if a, ok := base(v).(*ssa.Alloc); ok {
		for _, h := range w.held(a) {
			if pointers(h.Type()) || callableType(h.Type()) {
				r = r.union(w.deep(h, depth-1))
			}
		}
	}
	if mi, ok := v.(*ssa.MakeInterface); ok {
		r = r.union(w.deep(mi.X, depth-1))
	}
	if sl, ok := v.(*ssa.Slice); ok {
		r = r.union(w.deep(sl.X, depth))
	}
	if m, ok := v.(*ssa.MakeMap); ok {
		for _, h := range entries(m) {
			r = r.union(w.deep(h, depth-1))
		}
	}
	return r
}

func entries(m *ssa.MakeMap) []ssa.Value {
	refs := m.Referrers()
	if refs == nil {
		return nil
	}
	var out []ssa.Value
	for _, r := range *refs {
		if u, ok := r.(*ssa.MapUpdate); ok && u.Map == m {
			out = append(out, u.Key, u.Value)
		}
	}
	return out
}

func isMap(t types.Type) bool {
	tp, ok := t.(*types.TypeParam)
	if !ok {
		_, isMap := t.Underlying().(*types.Map)
		return isMap
	}
	iface, ok := tp.Constraint().Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for e := range iface.EmbeddedTypes() {
		u, ok := e.(*types.Union)
		if !ok {
			if _, m := e.Underlying().(*types.Map); m {
				return true
			}
			continue
		}
		for term := range u.Terms() {
			if _, m := term.Type().Underlying().(*types.Map); m {
				return true
			}
		}
	}
	return false
}

func distinct(vs []ssa.Value) []ssa.Value {
	seen := make(map[ssa.Value]bool, len(vs))
	return slices.DeleteFunc(slices.Clone(vs), func(v ssa.Value) bool {
		dup := seen[v]
		seen[v] = true
		return dup
	})
}

func notSentinel(g *ssa.Global) bool {
	return !types.Identical(g.Type().(*types.Pointer).Elem(), types.Universe.Lookup("error").Type())
}
