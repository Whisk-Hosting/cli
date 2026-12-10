package stub

import (
	"net/http"
	"strings"
)

type apiRoute struct {
	method string
	path   string
	prefix bool
	key    string
}

func apiRoutes(app string) []apiRoute {
	return []apiRoute{
		{http.MethodPost, app + "/events", false, "enqueue"},
		{http.MethodGet, app + "/flags/on", false, "flags"},
		{http.MethodPost, app + "/uploads/links", false, "links"},
		{http.MethodGet, app + "/approvals", false, "approvals"},
		{http.MethodPost, "/approvals/", true, "decide"},
		{http.MethodPost, app + "/email/send", false, "send-email"},
		{http.MethodGet, app + "/email/sent", false, "sent-email"},
		{http.MethodGet, app + "/email/sends/", true, "email-send"},
		{"", app + "/push", true, "push"},
		{http.MethodPost, app + "/cdn/purge", false, "cdn-purge"},
		{"", app + "/domains", true, "domains"},
		{"", app + "/email/domains", true, "email-domains"},
		{"", app + "/webhooks/", true, "webhooks"},
		{"", "/hooks/", true, "hooks"},
		{http.MethodPost, "/v1/stub/inbox", false, "receive-mail"},
		{"", app + "/inbox/addresses", true, "inbox-addresses"},
		{http.MethodGet, app + "/uploads/", true, "upload"},
		{http.MethodGet, "/v1/stub/files/", true, "file-content"},
		{"", "/v1/stub", false, "describe"},
	}
}

func routeAPI(path, method, app string) (string, string) {
	for _, rt := range apiRoutes(app) {
		if rt.method != "" && rt.method != method {
			continue
		}
		if rt.path == path || (rt.prefix && strings.HasPrefix(path, rt.path) && (strings.HasSuffix(rt.path, "/") || strings.HasPrefix(path, rt.path+"/"))) {
			return rt.key, strings.TrimPrefix(path, rt.path)
		}
	}
	return "inngest", ""
}
