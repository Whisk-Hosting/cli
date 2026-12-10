package stub

import (
	"net/http"
	"testing"
)

func TestRouteAPI(t *testing.T) {
	app := "/v1/orgs/o/apps/a"
	cases := []struct {
		method, path, key, rest string
	}{
		{http.MethodPost, app + "/events", "enqueue", ""},
		{http.MethodGet, app + "/events", "inngest", ""},
		{http.MethodGet, app + "/push/vapid", "push", "/vapid"},
		{http.MethodGet, app + "/pushy", "inngest", ""},
		{http.MethodGet, app + "/domains", "domains", ""},
		{http.MethodPost, app + "/domains/x/verify", "domains", "/x/verify"},
		{http.MethodGet, app + "/email/domains/x", "email-domains", "/x"},
		{http.MethodGet, app + "/webhooks/stripe/events", "webhooks", "stripe/events"},
		{http.MethodPost, "/hooks/stripe", "hooks", "stripe"},
		{http.MethodPost, "/v1/stub/inbox", "receive-mail", ""},
		{http.MethodGet, app + "/inbox/addresses", "inbox-addresses", ""},
		{http.MethodDelete, app + "/inbox/addresses/01J", "inbox-addresses", "/01J"},
		{http.MethodPost, app + "/uploads/links", "links", ""},
		{http.MethodGet, app + "/uploads/01J", "upload", "01J"},
		{http.MethodGet, "/v1/stub", "describe", ""},
		{http.MethodPut, "/api/inngest", "inngest", ""},
	}
	for _, c := range cases {
		if key, rest := routeAPI(c.path, c.method, app); key != c.key || rest != c.rest {
			t.Errorf("%s %s = %s %q, want %s %q", c.method, c.path, key, rest, c.key, c.rest)
		}
	}
}

func TestAddressRules(t *testing.T) {
	list := []stubAddress{{ID: "1", Name: "northside"}}
	for _, c := range []struct {
		req    addressRequest
		status int
	}{
		{addressRequest{Name: "southside", Label: "Southside agency"}, 0},
		{addressRequest{Name: "northside"}, 409},
		{addressRequest{Name: "North Side"}, 400},
		{addressRequest{Name: "ok", Label: "two\nlines"}, 400},
	} {
		if _, status := addressProblem(list, c.req); status != c.status {
			t.Errorf("%+v = %d, want %d", c.req, status, c.status)
		}
	}
	if kept, err := withoutAddress(list, "1"); err != nil || len(kept) != 0 || len(list) != 1 {
		t.Fatalf("withoutAddress = %v %v, list %v", kept, err, list)
	}
	for method, want := range map[string]string{"GET": "list", "POST": "add", "PUT": "unknown"} {
		if got := addressAction(method, ""); got != want {
			t.Errorf("%s = %s", method, got)
		}
	}
	if addressAction("DELETE", "/1") != "remove" || addressAction("DELETE", "") != "unknown" {
		t.Error("a removal needs an id")
	}
}
