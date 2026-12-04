package whisk

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// whisk email held lists the bound app's previews' held mail, narrows it to one preview, opens
// one message with its text or its HTML, and passes a refusal through with its code
// (CONTROL-PLANE.md §6.12 "Previews send to the team").
func TestEmailHeld(t *testing.T) {
	var envs []string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/orgs/acme/apps/crm/email/held", func(w http.ResponseWriter, r *http.Request) {
		envs = append(envs, r.URL.Query().Get("env"))
		items := []any{map[string]any{"id": "01HELD", "environment": "preview:shop", "held": []string{"buyer@example.com"},
			"from": "Acme <crm.acme@whisk.page>", "subject": "123456 is your sign-in code", "attachments": 0, "kept_at": "2026-12-04T03:00:00Z"}}
		if r.URL.Query().Get("env") == "preview:none" {
			items = []any{}
		}
		writeJSON(w, 200, map[string]any{"items": items})
	})
	mux.HandleFunc("GET /v1/orgs/acme/apps/crm/email/held/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "01HELD" {
			writeJSON(w, 404, map[string]any{"error": map[string]any{"code": "HELD_EMAIL_NOT_FOUND",
				"message": "No held message " + r.PathValue("id") + " in crm's previews.", "fix": "List them with whisk email held."}})
			return
		}
		writeJSON(w, 200, map[string]any{"id": "01HELD", "environment": "preview:shop", "held": []string{"buyer@example.com"},
			"from": "Acme <crm.acme@whisk.page>", "subject": "123456 is your sign-in code", "text": "Your code is 123456",
			"html": "<p>Your code is <b>123456</b></p>", "attachments": 1, "kept_at": "2026-12-04T03:00:00Z"})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		writeJSON(w, 404, map[string]any{"error": map[string]any{"code": "NOT_FOUND", "message": r.URL.Path, "fix": "check the path"}})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	dir := boundDir(t, srv.URL)

	r := runRemote(t, dir, srv.URL, nil, "email", "held")
	if r.Code != 0 || !strings.Contains(r.Stdout, "01HELD") || !strings.Contains(r.Stdout, "buyer@example.com") || !strings.Contains(r.Stdout, "whisk email held <id>") {
		t.Errorf("the list: %+v", r)
	}
	r = runRemote(t, dir, srv.URL, nil, "email", "held", "--env", "preview:none")
	if r.Code != 0 || !strings.Contains(r.Stdout, "No preview has held any mail") {
		t.Errorf("an empty list: %+v", r)
	}
	r = runRemote(t, dir, srv.URL, nil, "email", "held", "01HELD")
	if r.Code != 0 || !strings.Contains(r.Stdout, "Your code is 123456") || !strings.Contains(r.Stdout, "held, not sent") || !strings.Contains(r.Stdout, "Attachments: 1, not kept") {
		t.Errorf("one message: %+v", r)
	}
	r = runRemote(t, dir, srv.URL, nil, "email", "held", "01HELD", "--html")
	if r.Code != 0 || !strings.Contains(r.Stdout, "<b>123456</b>") {
		t.Errorf("its HTML: %+v", r)
	}
	r = runRemote(t, dir, srv.URL, nil, "email", "held", "01HELD", "--json")
	email, _ := r.JSON["email"].(map[string]any)
	if r.Code != 0 || email["text"] != "Your code is 123456" {
		t.Errorf("--json: %+v", r)
	}
	r = runRemote(t, dir, srv.URL, nil, "email", "held", "01GONE", "--json")
	if r.Code == 0 || errCode(r) != "HELD_EMAIL_NOT_FOUND" {
		t.Errorf("an unknown id: %+v", r)
	}
	if len(envs) != 2 || envs[0] != "" || envs[1] != "preview:none" {
		t.Errorf("listed with env %v", envs)
	}
}
