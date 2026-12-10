//purity:shell
package stub

import "net/http"

type apiHandler func(w http.ResponseWriter, r *http.Request, rest string)

func (a *api) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key, rest := routeAPI(r.URL.Path, r.Method, appPrefix(a.stub.orgID, a.stub.appID))
	a.handlers()[key](w, r, rest)
}

func appPrefix(org, app string) string { return "/v1/orgs/" + org + "/apps/" + app }

func (a *api) handlers() map[string]apiHandler {
	return map[string]apiHandler{
		"enqueue":         func(w http.ResponseWriter, r *http.Request, _ string) { a.enqueue(w, r) },
		"flags":           func(w http.ResponseWriter, r *http.Request, _ string) { a.flagsOn(w, r) },
		"links":           func(w http.ResponseWriter, r *http.Request, _ string) { a.links(w, r) },
		"approvals":       a.approvals,
		"decide":          a.decide,
		"send-email":      func(w http.ResponseWriter, r *http.Request, _ string) { a.sendEmail(w, r) },
		"sent-email":      a.sentEmail,
		"email-send":      a.emailSend,
		"push":            a.push,
		"cdn-purge":       func(w http.ResponseWriter, r *http.Request, _ string) { a.cdnPurge(w, r) },
		"domains":         a.domains,
		"email-domains":   a.emailDomains,
		"webhooks":        a.webhooks,
		"hooks":           a.stub.hooks.receive,
		"receive-mail":    func(w http.ResponseWriter, r *http.Request, _ string) { a.receiveMail(w, r) },
		"inbox-addresses": a.inboxAddresses,
		"upload":          a.upload,
		"file-content":    a.fileContent,
		"describe":        a.describe,
		"inngest":         func(w http.ResponseWriter, r *http.Request, _ string) { a.proxyInngest(w, r) },
	}
}

func (a *api) approvals(w http.ResponseWriter, r *http.Request, _ string) {
	writeJSON(w, 200, map[string]any{"approvals": a.stub.store.approvalList(r.URL.Query().Get("status"))})
}

func (a *api) sentEmail(w http.ResponseWriter, _ *http.Request, _ string) {
	writeJSON(w, 200, map[string]any{"emails": a.stub.store.mailList()})
}

func (a *api) describe(w http.ResponseWriter, _ *http.Request, _ string) {
	writeJSON(w, 200, a.stub.describe())
}
