package purity

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Summary struct {
	Effects          Effect
	Witness          string
	MutParams        uint64
	CallParams       uint64
	AliasParams      uint64
	AliasOther       bool
	AliasGlobals     []string
	AliasSentinels   []string
	Result           *Summary
	Shown            Effect
	ShownWitness     string
	ShownParams      uint64
	Scrambles        bool
	ScramblesWitness string
}

type funcFact struct{ S Summary }

func (*funcFact) AFact() {}

func (f *funcFact) String() string { return f.S.String() }

func (s Summary) String() string {
	parts := []string{}
	if s.Effects != 0 {
		parts = append(parts, describe(s.Effects)+" ("+s.Witness+")")
	}
	if s.MutParams != 0 {
		parts = append(parts, fmt.Sprintf("changes %b", s.MutParams))
	}
	if s.CallParams != 0 {
		parts = append(parts, fmt.Sprintf("calls %b", s.CallParams))
	}
	if len(parts) == 0 {
		return "pure"
	}
	return strings.Join(parts, "; ")
}

type globalFact struct {
	Mutable bool
	Taint   Effect
	Witness string
}

func (*globalFact) AFact() {}

func (g *globalFact) String() string {
	return fmt.Sprintf("mutable=%v taint=%s", g.Mutable, describe(g.Taint))
}

func equal(a, b *Summary) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Effects == b.Effects && a.MutParams == b.MutParams && a.CallParams == b.CallParams &&
		a.AliasParams == b.AliasParams && a.AliasOther == b.AliasOther &&
		slices.Equal(a.AliasGlobals, b.AliasGlobals) && slices.Equal(a.AliasSentinels, b.AliasSentinels) && a.Shown == b.Shown && a.ShownParams == b.ShownParams && a.Scrambles == b.Scrambles &&
		equal(a.Result, b.Result)
}

func join(a, b *Summary) *Summary {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	out := *a
	if rank(b.Effects) < rank(a.Effects) {
		out.Witness = b.Witness
	}
	out.Effects |= b.Effects
	out.MutParams |= b.MutParams
	out.CallParams |= b.CallParams
	out.AliasParams |= b.AliasParams
	out.AliasOther = out.AliasOther || b.AliasOther
	out.AliasGlobals = names(a.AliasGlobals, b.AliasGlobals)
	out.AliasSentinels = names(a.AliasSentinels, b.AliasSentinels)
	out.Result = join(a.Result, b.Result)
	out.Shown |= b.Shown
	out.ShownParams |= b.ShownParams
	out.ShownWitness = cmp.Or(out.ShownWitness, b.ShownWitness)
	out.Scrambles = out.Scrambles || b.Scrambles
	out.ScramblesWitness = cmp.Or(out.ScramblesWitness, b.ScramblesWitness)
	return &out
}

const maxChain = 4

func chain(name, witness string) string {
	if witness == "" || witness == name {
		return name
	}
	if strings.Count(witness, " → ") >= maxChain {
		parts := strings.Split(witness, " → ")
		return name + " → … → " + parts[len(parts)-1]
	}
	return name + " → " + witness
}

func names(a, b []string) []string {
	return slices.Compact(slices.Sorted(slices.Values(append(slices.Clip(a), b...))))
}
