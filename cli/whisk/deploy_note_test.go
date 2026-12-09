package whisk

import (
	"errors"
	"strings"
	"testing"

	"github.com/whisk-run/cli/internal/output"
)

func TestDeployMessage(t *testing.T) {
	for _, c := range []struct {
		name, given, commit, refused string
	}{
		{"none", "", "whisk deploy", ""},
		{"a title", "Invoices can be paid by card", "Invoices can be paid by card", ""},
		{"a title and lines from each -m", "Invoices can be paid by card\n\nThe invoice page has a Pay button\n\nReceipts go by email", "Invoices can be paid by card\n\n- The invoice page has a Pay button\n- Receipts go by email", ""},
		{"a paragraph is refused", strings.Repeat("Invoices can be paid ", 5), "", "is 104 characters"},
		{"a long line is refused", "Invoices\n\n" + strings.Repeat("x", 161), "", "Line 1 under the title is 161 characters"},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := messageRefused(c.given)
			var e *output.Error
			switch {
			case c.refused == "" && err != nil:
				t.Fatalf("messageRefused(%q) = %v", c.given, err)
			case c.refused != "" && (!errors.As(err, &e) || e.Code != "CHANGE_NOTE_INVALID" || !strings.Contains(e.Message, c.refused)):
				t.Fatalf("messageRefused(%q) = %v, want CHANGE_NOTE_INVALID saying %q", c.given, err, c.refused)
			case c.refused == "" && commitMessage(c.given) != c.commit:
				t.Fatalf("commitMessage(%q) = %q, want %q", c.given, commitMessage(c.given), c.commit)
			}
		})
	}
}
