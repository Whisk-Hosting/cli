package connect

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

type AI struct {
	SpendCap *SpendCap  `json:"spend_cap,omitempty"`
	Cost     []CostPart `json:"cost"`
	Free     []string   `json:"free,omitempty"`
}

type SpendCap struct {
	PerDay   float64 `json:"per_day,omitempty"`
	PerWeek  float64 `json:"per_week,omitempty"`
	PerMonth float64 `json:"per_month,omitempty"`
	Total    float64 `json:"total,omitempty"`
}

type CostPart struct {
	At            Pointers `json:"at"`
	USDPerMillion float64  `json:"usd_per_million,omitempty"`
	USDEach       float64  `json:"usd_each,omitempty"`
}

type Pointers []string

func (p *Pointers) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		*p = Pointers{one}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return errors.New("a JSON pointer or a list of them")
	}
	*p = many
	return nil
}

const (
	PeriodDay   = "day"
	PeriodWeek  = "week"
	PeriodMonth = "month"
	PeriodTotal = "total"
)

var Periods = []string{PeriodDay, PeriodWeek, PeriodMonth, PeriodTotal}

const (
	MinCap          = 0.01
	MaxCap          = 1000000
	MaxCostParts    = 8
	MaxCostPointers = 4
	MaxPrice        = 1000000
)

func (s SpendCap) Caps() map[string]float64 {
	return maps.Collect(func(yield func(string, float64) bool) {
		for _, c := range []periodCap{{PeriodDay, s.PerDay}, {PeriodWeek, s.PerWeek}, {PeriodMonth, s.PerMonth}, {PeriodTotal, s.Total}} {
			if c.usd != 0 && !yield(c.period, c.usd) {
				return
			}
		}
	})
}

type periodCap struct {
	period string
	usd    float64
}

func Micros(usd float64) int64 { return int64(math.Round(usd * 1e6)) }

func USD(micros int64) float64 { return float64(micros) / 1e6 }

func IsAI(c Connection) bool { return c.AI != nil }

type CapProblem struct{ At, Message string }

func CapProblems(s SpendCap) []CapProblem {
	caps := s.Caps()
	if len(caps) == 0 {
		return []CapProblem{{Message: "name per_day, per_week, per_month or total in US dollars"}}
	}
	return slices.Collect(func(yield func(CapProblem) bool) {
		for _, p := range Periods {
			v, ok := caps[p]
			key := map[string]string{PeriodDay: "per_day", PeriodWeek: "per_week", PeriodMonth: "per_month", PeriodTotal: "total"}[p]
			if ok && (v < MinCap || v > MaxCap || math.IsNaN(v)) && !yield(CapProblem{At: "/" + key, Message: fmt.Sprintf("between %.2f and %.0f US dollars", MinCap, float64(MaxCap))}) {
				return
			}
		}
	})
}

func (a *AI) WithoutCap() *AI {
	if a == nil {
		return nil
	}
	out := *a
	out.SpendCap = nil
	return &out
}

func checkAI(c Connection, add func(string, string, ...any)) {
	a := c.AI
	if a == nil {
		if host := hostOf(c.URL); AIHost(host) {
			add("/ai", "%s is an AI model's API, so this is an AI connection: add ai with its spend_cap and cost (whisk skill, \"AI models\")", host)
		}
		return
	}
	if a.SpendCap != nil {
		for _, problem := range CapProblems(*a.SpendCap) {
			add("/ai/spend_cap"+problem.At, "%s", problem.Message)
		}
	}
	if len(a.Cost) == 0 {
		add("/ai/cost", "name where each answer says what it cost: token counts with usd_per_million, or a cost with usd_each (whisk skill, \"AI models\", lists each provider's)")
	}
	if len(a.Cost) > MaxCostParts {
		add("/ai/cost", "at most %d parts", MaxCostParts)
	}
	for i, part := range a.Cost {
		p := fmt.Sprintf("/ai/cost/%d", i)
		if len(part.At) == 0 || len(part.At) > MaxCostPointers {
			add(p+"/at", "1 to %d JSON pointers into the answer, such as /usage/prompt_tokens", MaxCostPointers)
		}
		for j, ptr := range part.At {
			if _, err := pointer(ptr); err != nil {
				add(fmt.Sprintf("%s/at/%d", p, j), "%s", err.Error())
			}
		}
		priced := 0
		for _, v := range []float64{part.USDPerMillion, part.USDEach} {
			if v != 0 {
				priced++
			}
			if v < 0 || v > MaxPrice || math.IsNaN(v) {
				add(p, "a price is above 0 and at most %d US dollars", MaxPrice)
			}
		}
		if priced != 1 {
			add(p, "exactly one price: usd_per_million for tokens, or usd_each")
		}
	}
	names := map[string]bool{}
	for _, o := range c.Operations {
		names[strings.ToLower(o.Name)] = true
	}
	for i, f := range a.Free {
		if !names[strings.ToLower(f)] {
			add(fmt.Sprintf("/ai/free/%d", i), "%q is not one of the connection's operations", f)
		}
	}
}

var aiHosts = map[string]bool{
	"api.openai.com": true, "api.anthropic.com": true, "generativelanguage.googleapis.com": true,
	"aiplatform.googleapis.com": true, "openrouter.ai": true, "api.mistral.ai": true,
	"api.groq.com": true, "api.x.ai": true, "api.deepseek.com": true, "api.together.xyz": true,
	"api.fireworks.ai": true, "api.perplexity.ai": true, "api.cohere.com": true, "api.cohere.ai": true,
}

func AIHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	return aiHosts[host] || strings.HasSuffix(host, ".openai.azure.com") || strings.HasSuffix(host, "-aiplatform.googleapis.com")
}

func (a AI) IsFree(operation string) bool {
	for _, f := range a.Free {
		if strings.EqualFold(f, operation) {
			return true
		}
	}
	return false
}

func (a AI) Price(values map[int]float64) (micros int64, found bool) {
	total := 0.0
	for i, part := range a.Cost {
		v, ok := values[i]
		if !ok {
			continue
		}
		found = true
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		total += v*part.USDPerMillion + v*part.USDEach*1e6
	}
	if total > math.MaxInt64/2 {
		return math.MaxInt64 / 2, found
	}
	return int64(math.Ceil(total - 1e-9)), found
}

type AISummary struct {
	Caps  map[string]float64 `json:"caps"`
	Parts []AIPart           `json:"parts"`
	Free  []string           `json:"free"`
}

type AIPart struct {
	At            []string `json:"at"`
	USDPerMillion float64  `json:"usd_per_million,omitempty"`
	USDEach       float64  `json:"usd_each,omitempty"`
}

func describeAI(a *AI) *AISummary {
	if a == nil {
		return nil
	}
	s := &AISummary{Caps: map[string]float64{}, Parts: []AIPart{}, Free: append([]string{}, a.Free...)}
	if a.SpendCap != nil {
		s.Caps = a.SpendCap.Caps()
	}
	for _, p := range a.Cost {
		s.Parts = append(s.Parts, AIPart{At: append([]string{}, p.At...), USDPerMillion: p.USDPerMillion, USDEach: p.USDEach})
	}
	return s
}

type meterTarget struct{ part, rank int }

func targets(a AI) map[string][]meterTarget {
	out := map[string][]meterTarget{}
	for i, part := range a.Cost {
		for r, p := range part.At {
			toks, err := pointer(p)
			if err != nil {
				continue
			}
			k := strings.Join(toks, "\x00")
			out[k] = append(out[k], meterTarget{i, r})
		}
	}
	return out
}

func numberOf(v any) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case float64:
		return n, true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f, err == nil
	}
	return 0, false
}

func (a AI) Unreadable(operation, method string, status int, found, complete bool) bool {
	return !found && complete && status/100 == 2 && method != "GET" && method != "HEAD" && !a.IsFree(operation)
}
