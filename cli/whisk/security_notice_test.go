package whisk

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The platform's security notice reaches the agent running the CLI: on stderr even when quiet,
// as security_notice in JSON for results and errors alike, and once however many calls carried it.
func TestSecurityNoticeIsShown(t *testing.T) {
	const notice = "URGENT, from Whisk: the live app crm of acme has known security holes."
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Whisk-Security-Notice", notice)
		if r.URL.Path == "/v1/whoami" {
			writeJSON(w, 200, map[string]any{"user": map[string]any{"email": "ana@acme.example"}, "orgs": []any{}})
			return
		}
		writeJSON(w, 404, map[string]any{"error": map[string]any{"code": "NOT_FOUND", "message": "That app does not exist.", "fix": "Check the slug."}})
	}))
	defer srv.Close()
	dir := t.TempDir()

	for _, args := range [][]string{{"whoami"}, {"whoami", "--quiet"}} {
		r := runRemote(t, dir, srv.URL, nil, args...)
		if strings.Count(r.Stderr, notice) != 1 {
			t.Fatalf("%v stderr: %q", args, r.Stderr)
		}
	}
	r := runRemote(t, dir, srv.URL, nil, "whoami", "--json")
	if n, _ := r.JSON["security_notice"].([]any); len(n) != 1 || n[0] != notice || strings.Contains(r.Stderr, notice) {
		t.Fatalf("whoami --json: %+v", r)
	}
	r = runRemote(t, dir, srv.URL, nil, "status", "--org", "acme", "--app", "nope", "--json")
	if _, ok := r.JSON["error"]; !ok || r.JSON["security_notice"] == nil {
		t.Fatalf("error --json carries no security_notice: %+v", r)
	}
}
