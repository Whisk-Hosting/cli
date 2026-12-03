package loghide

import (
	"strings"
	"testing"
)

func TestHide(t *testing.T) {
	fields := Rules{Fields: []string{"tax_number", "card"}}
	patterns := Rules{Patterns: []string{"###-##-####", "??######"}}
	cards := Rules{Cards: true}
	emails := Rules{Emails: true}
	for _, tc := range []struct {
		name  string
		rules Rules
		in    string
		want  string
	}{
		{"nothing to hide", Rules{}, `tax_number=123`, `tax_number=123`},
		{"json string", fields, `{"tax_number": "123-456-789", "ok": 1}`, `{"tax_number": "[HIDDEN:tax_number]", "ok": 1}`},
		{"json number", fields, `{"tax_number":123456789,"ok":1}`, `{"tax_number":[HIDDEN:tax_number],"ok":1}`},
		{"key=value", fields, `saved tax_number=123456789 for 4`, `saved tax_number=[HIDDEN:tax_number] for 4`},
		{"either case", fields, `TAX_Number: 99`, `TAX_Number: [HIDDEN:tax_number]`},
		{"single quotes", fields, `{'card': '4111 1111'}`, `{'card': '[HIDDEN:card]'}`},
		{"escaped quote stays inside", fields, `card="a\"b" next`, `card="[HIDDEN:card]" next`},
		{"unclosed quote hides the rest", fields, `card="abc def`, `card="[HIDDEN:card]`},
		{"query string", fields, `/pay?card=4111&x=1`, `/pay?card=[HIDDEN:card]&x=1`},
		{"part of a longer name", fields, `discard=5 card_type=visa`, `discard=5 card_type=visa`},
		{"name not set", fields, `card declined`, `card declined`},
		{"nested object kept", fields, `{"card": {"last4": "1111"}}`, `{"card": {"last4": "1111"}}`},
		{"every place", fields, `card=1 card=2`, `card=[HIDDEN:card] card=[HIDDEN:card]`},
		{"pattern", patterns, `ssn 123-45-6789.`, `ssn [HIDDEN:pattern].`},
		{"pattern letters either case", patterns, `passport ab123456 ok`, `passport [HIDDEN:pattern] ok`},
		{"pattern inside a longer number", patterns, `1123-45-67890`, `1123-45-67890`},
		{"card plain", cards, `paid with 4111111111111111 ok`, `paid with [HIDDEN:card] ok`},
		{"card spaced", cards, `card 4111 1111 1111 1111`, `card [HIDDEN:card]`},
		{"card dashed", cards, `5500-0000-0000-0004.`, `[HIDDEN:card].`},
		{"amex spaced", cards, `3782 822463 10005`, `[HIDDEN:card]`},
		{"not luhn", cards, `order 4111111111111112`, `order 4111111111111112`},
		{"too short", cards, `id 424242424242`, `id 424242424242`},
		{"in a word", cards, `x4111111111111111`, `x4111111111111111`},
		{"email", emails, `sent to jo.smith+x@example.co.uk.`, `sent to [HIDDEN:email].`},
		{"two emails", emails, `a@b.io,c@d.org`, `[HIDDEN:email],[HIDDEN:email]`},
		{"not an email", emails, `@handle and x@localhost and y@1.2`, `@handle and x@localhost and y@1.2`},
		{"letters outside ascii", emails, "é@example.com", "é@example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Hide(tc.in, tc.rules); got != tc.want {
				t.Errorf("Hide(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	got, p := Normalize(Rules{Fields: []string{" Tax_Number ", "tax_number", "", "card"}, Patterns: []string{"###-###", "###-###", " ##-## "}, Cards: true})
	if p != nil {
		t.Fatal(p)
	}
	if strings.Join(got.Fields, ",") != "tax_number,card" || strings.Join(got.Patterns, ",") != "###-###,##-##" || !got.Cards || got.Emails {
		t.Errorf("Normalize = %+v", got)
	}
	for _, tc := range []struct {
		name  string
		rules Rules
	}{
		{"name with a space", Rules{Fields: []string{"tax number"}}},
		{"name too long", Rules{Fields: []string{strings.Repeat("a", MaxNameLength+1)}}},
		{"pattern with too few holes", Rules{Patterns: []string{"#-#-#"}}},
		{"pattern with a tab", Rules{Patterns: []string{"####\t####"}}},
		{"pattern too long", Rules{Patterns: []string{strings.Repeat("#", MaxPattern+1)}}},
		{"too many fields", Rules{Fields: names(MaxFields + 1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, p := Normalize(tc.rules); p == nil || p.Fix == "" {
				t.Errorf("Normalize(%+v) took it", tc.rules)
			}
		})
	}
}

func names(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "f" + strings.Repeat("x", i)
	}
	return out
}
