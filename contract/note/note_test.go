package note

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	long := strings.Repeat("a", 250)
	many := "Tidy\n\n" + strings.Repeat("- one more\n", 20)
	for _, c := range []struct {
		name, message string
		want          Note
	}{
		{"empty", "", Note{Changes: []string{}}},
		{"title only", "Add a booking page\n", Note{Title: "Add a booking page", Changes: []string{}}},
		{"leading blank lines", "\n\n  Add a booking page\n", Note{Title: "Add a booking page", Changes: []string{}}},
		{"one change a line", "Bookings open online\n\nCustomers can book a table from the home page.\nYou get an email for each booking.\n", Note{Title: "Bookings open online", Changes: []string{"Customers can book a table from the home page.", "You get an email for each booking."}}},
		{"bullets and blank lines", "Bookings\n\n- Customers can book\n\n* You get an email\n• Old bookings stay\n", Note{Title: "Bookings", Changes: []string{"Customers can book", "You get an email", "Old bookings stay"}}},
		{"body straight after title", "Bookings\nCustomers can book\n", Note{Title: "Bookings", Changes: []string{"Customers can book"}}},
		{"trailers dropped", "Bookings\n\nCustomers can book\n\nCo-Authored-By: Someone <a@example.com>\nSigned-off-by: Someone <a@example.com>\n", Note{Title: "Bookings", Changes: []string{"Customers can book"}}},
		{"release trailer dropped", "Bookings\n\nCustomers can book\n\nRelease: patch\n", Note{Title: "Bookings", Changes: []string{"Customers can book"}}},
		{"only trailers", "Bookings\n\nCo-authored-by: Someone <a@example.com>\n", Note{Title: "Bookings", Changes: []string{}}},
		{"a change that looks like a key stays", "Bookings\n\nNote: bookings close at 9 pm\n", Note{Title: "Bookings", Changes: []string{"Note: bookings close at 9 pm"}}},
		{"trailers mixed with changes stay", "Bookings\n\nCustomers can book\nSigned-off-by: Someone\n", Note{Title: "Bookings", Changes: []string{"Customers can book", "Signed-off-by: Someone"}}},
		{"control characters", "Book\x07ings\r\n\r\nCustomers\tcan book\r\n", Note{Title: "Book ings", Changes: []string{"Customers can book"}}},
		{"long line kept whole", "Bookings\n\n" + long, Note{Title: "Bookings", Changes: []string{long}}},
		{"wrapped lines join", "Call library\n\nChecks beyond the stage a call reached are\nn/a, decided in code.\nA card read in groups was missed: lines\nwere joined by one speaker.\n", Note{Title: "Call library", Changes: []string{"Checks beyond the stage a call reached are n/a, decided in code.", "A card read in groups was missed: lines were joined by one speaker."}}},
		{"wrapped after a joining word", "Forms\n\nThe page tells the\nAnalytics tool of each enquiry\n", Note{Title: "Forms", Changes: []string{"The page tells the Analytics tool of each enquiry"}}},
		{"a paragraph becomes its sentences", "Portal dashboard\n\nThe portal opens on a dashboard. V.LOCK is offered in 3, 5 and 6mm only. Shorter labels throughout.\n", Note{Title: "Portal dashboard", Changes: []string{"The portal opens on a dashboard.", "V.LOCK is offered in 3, 5 and 6mm only.", "Shorter labels throughout."}}},
		{"short lines without stops stay apart", "Cutoff\n\nOrders placed before 2 pm say they ship today\nThe cutoff time can be changed in Settings\n", Note{Title: "Cutoff", Changes: []string{"Orders placed before 2 pm say they ship today", "The cutoff time can be changed in Settings"}}},
		{"a bullet never joins the line before", "Bookings\n\n- Customers can book a table from the\n- home page\n", Note{Title: "Bookings", Changes: []string{"Customers can book a table from the", "home page"}}},
		{"every line read", many, Note{Title: "Tidy", Changes: strings.Split(strings.TrimSuffix(strings.Repeat("one more\n", 20), "\n"), "\n")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Read(c.message); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Read(%q) = %#v, want %#v", c.message, got, c.want)
			}
		})
	}
}

func TestFit(t *testing.T) {
	paragraph := "Invoice export: the invoices page exports any month to a spreadsheet (CSV by default; Excel also offered) with its own totals, rows and saved filters. On the first of each month the export runs by itself."
	words := strings.Repeat("word ", 40)
	for _, c := range []struct {
		name string
		in   Note
		want Note
	}{
		{"fits already", Note{Title: "Bookings open online", Changes: []string{"Customers can book"}}, Note{Title: "Bookings open online", Changes: []string{"Customers can book"}}},
		{"a paragraph splits at its label", Read(paragraph), Note{Title: "Invoice export", Changes: []string{"The invoices page exports any month to a spreadsheet (CSV by default; Excel also offered) with its own totals, rows and saved filters.", "On the first of each month the export runs by itself."}}},
		{"a short first sentence is the title", Note{Title: "Bookings open online. Customers can book a table from the home page, and you get an email for each one."}, Note{Title: "Bookings open online", Changes: []string{"Customers can book a table from the home page, and you get an email for each one."}}},
		{"one long sentence is cut and kept whole below", Note{Title: strings.TrimSpace(words)}, Note{Title: strings.TrimSpace(strings.Repeat("word ", 14)) + "…", Changes: []string{strings.TrimSpace(strings.Repeat("word ", 31)) + "…"}}},
		{"long lines are cut", Note{Title: "Tidy", Changes: []string{strings.TrimSpace(words)}}, Note{Title: "Tidy", Changes: []string{strings.TrimSpace(strings.Repeat("word ", 31)) + "…"}}},
		{"at most twelve lines", Note{Title: "Tidy", Changes: strings.Split(strings.Repeat("x,", 20)[:39], ",")}, Note{Title: "Tidy", Changes: strings.Split(strings.Repeat("x,", 12)[:23], ",")}},
		{"empty lines dropped", Note{Title: "Tidy", Changes: []string{" ", "One"}}, Note{Title: "Tidy", Changes: []string{"One"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := Fit(c.in)
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Fit(%#v)\n got %#v\nwant %#v", c.in, got, c.want)
			}
			if !Fits(got) {
				t.Fatalf("Fit(%#v) = %#v, which does not fit: %v", c.in, got, Problems(got))
			}
		})
	}
}

func TestProblems(t *testing.T) {
	for _, c := range []struct {
		name string
		in   Note
		want []string
	}{
		{"fits", Note{Title: "Bookings open online", Changes: []string{"Customers can book"}}, []string{}},
		{"no title", Note{Title: " "}, []string{"The change has no title."}},
		{"two-line title", Note{Title: "Bookings\nopen"}, []string{"The change's title is more than one line."}},
		{"long title", Note{Title: strings.Repeat("a", 80)}, []string{"The change's title is 80 characters, and a title is at most 72."}},
		{"too many lines", Note{Title: "Tidy", Changes: strings.Split(strings.Repeat("x,", 13)[:25], ",")}, []string{"The change has 13 lines under its title, and it takes at most 12."}},
		{"bad lines", Note{Title: "Tidy", Changes: []string{"", "a\nb", strings.Repeat("a", 161)}}, []string{"Line 1 under the title is empty.", "Line 2 under the title is more than one line.", "Line 3 under the title is 161 characters, and a line is at most 160."}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Problems(c.in); !slices.Equal(got, c.want) {
				t.Fatalf("Problems(%#v) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestMessageReadsBack(t *testing.T) {
	for _, n := range []Note{
		{Title: "Bookings open online", Changes: []string{}},
		{Title: "Bookings open online", Changes: []string{"Customers can book a table", "You get an email for each booking"}},
	} {
		if got := Read(Message(n)); !reflect.DeepEqual(got, n) {
			t.Fatalf("Read(Message(%#v)) = %#v", n, got)
		}
	}
}

func TestAdvice(t *testing.T) {
	for _, c := range []struct {
		name, message, want string
	}{
		{"empty", "", ""},
		{"title and lines", "Show the cutoff\n\nOrders before 2 pm ship today\n", ""},
		{"title only", "Portal: call galvanised just Galvanised\n", "no lines under it"},
		{"title and trailers only", "Bookings\n\nCo-authored-by: Someone <a@example.com>\n", "no lines under it"},
		{"long title", strings.Repeat("word ", 20) + "\n\nOne thing changed\n", Code},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := Advice(c.message, "the commit")
			if c.want == "" && got != "" || c.want != "" && !strings.Contains(got, c.want) {
				t.Fatalf("Advice(%q) = %q, want it to hold %q", c.message, got, c.want)
			}
		})
	}
}
