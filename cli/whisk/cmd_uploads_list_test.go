package whisk

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// whisk uploads list --env asks the API for the uploads in one environment's files, on every
// page, and says so when it has none; the API's NOT_FOUND for a name the app has no environment
// of reaches the agent with its fix; without --env every environment's are listed.
func TestUploadsListOfOneEnvironment(t *testing.T) {
	asked := []string{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/orgs/acme/apps/crm/uploads", func(w http.ResponseWriter, r *http.Request) {
		env, cursor := r.URL.Query().Get("env"), r.URL.Query().Get("cursor")
		asked = append(asked, env+"@"+cursor)
		switch {
		case env == "preview:nope":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"code": "NOT_FOUND",
				"message": `The app has no environment named "preview:nope".`, "fix": "Name production or preview:<branch>, as whisk envs list shows them."}})
		case env == "preview:empty":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
		case cursor == "":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": "u_2", "filename": "b.txt", "status": "clean"}}, "next_cursor": "u_2"})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": "u_1", "filename": "a.txt", "status": "clean"}}})
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	dir := boundDir(t, srv.URL)

	r := runRemote(t, dir, srv.URL, nil, "uploads", "list", "--env", "preview:form", "--json")
	if r.Code != 0 || !strings.Contains(r.Stdout, `"u_2"`) || !strings.Contains(r.Stdout, `"u_1"`) {
		t.Fatalf("uploads list --env: %+v", r)
	}
	r = runRemote(t, dir, srv.URL, nil, "uploads", "list", "--env", "preview:empty")
	if r.Code != 0 || !strings.Contains(r.Stdout, "No uploads in preview:empty yet.") {
		t.Fatalf("an environment with none: %+v", r)
	}
	r = runRemote(t, dir, srv.URL, nil, "uploads", "list", "--env", "preview:nope", "--json")
	if r.Code == 0 || errCode(r) != "NOT_FOUND" || !strings.Contains(r.Stdout+r.Stderr, "whisk envs list") {
		t.Fatalf("an unknown environment: %+v", r)
	}
	r = runRemote(t, dir, srv.URL, nil, "uploads", "list", "--json")
	if r.Code != 0 || !strings.Contains(r.Stdout, `"u_1"`) {
		t.Fatalf("uploads list: %+v", r)
	}
	want := "preview:form@,preview:form@u_2,preview:empty@,preview:nope@,@,@u_2"
	if strings.Join(asked, ",") != want {
		t.Errorf("asked = %q, want %q", strings.Join(asked, ","), want)
	}
}
