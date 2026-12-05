package whisk

import (
	"testing"
	"time"

	"github.com/whisk-run/cli/internal/api"
)

func TestManagedWords(t *testing.T) {
	zero, price := int64(0), int64(4900)
	months := map[*int64]string{nil: "-", &zero: "included", &price: "USD 49.00 a month"}
	for c, want := range months {
		if got := monthText(c); got != want {
			t.Errorf("monthText = %q, want %q", got, want)
		}
	}
	reasons := []struct {
		p    api.ManagedProduct
		want string
	}{
		{api.ManagedProduct{Available: true}, "yes"},
		{api.ManagedProduct{Unavailable: "plan"}, "no: not in this plan"},
		{api.ManagedProduct{Unavailable: "trial"}, "no: not during the free trial"},
		{api.ManagedProduct{Unavailable: "no_release"}, "no: no release ready yet"},
		{api.ManagedProduct{Unavailable: "frozen"}, "no: frozen"},
		{api.ManagedProduct{Available: false, Unavailable: ""}, "no"},
		{api.ManagedProduct{Available: true, Unavailable: "plan"}, "yes"},
		{api.ManagedProduct{Unavailable: "retired", Slug: "older"}, "no: no longer offered"},
	}
	for _, c := range reasons {
		if got := unavailableText(c.p); got != c.want {
			t.Errorf("unavailableText(%+v) = %q, want %q", c.p, got, c.want)
		}
	}
	paused := time.Date(2026, 10, 10, 1, 0, 0, 0, time.UTC)
	statuses := []struct {
		a    api.App
		want string
	}{
		{api.App{Status: "running"}, "running"},
		{api.App{Status: "sleeping", PausedAt: &paused}, "sleeping, paused"},
	}
	for _, c := range statuses {
		if got := appStatusText(c.a); got != c.want {
			t.Errorf("appStatusText = %q, want %q", got, c.want)
		}
	}
}
