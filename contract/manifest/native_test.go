package manifest

import (
	"strings"
	"testing"
)

// The app's own phone and desktop apps (CONTRACT.md §4, CADDY.md §5.1 "Phone and desktop apps"): where their
// sign-in goes back to.
func TestNative(t *testing.T) {
	m, err := Parse([]byte("whisk: 1\nname: jobs\nnative:\n  redirect_uris: ['com.example.jobs:/signed-in', 'http://127.0.0.1/callback', 'https://jobs.example.com/app']\n"))
	if err != nil {
		t.Fatal(err)
	}
	if m.Native == nil || strings.Join(m.Native.RedirectURIs, ",") != "com.example.jobs:/signed-in,http://127.0.0.1/callback,https://jobs.example.com/app" {
		t.Fatalf("native = %+v", m.Native)
	}
	if none, _ := Parse([]byte("whisk: 1\nname: jobs\n")); none.Native != nil {
		t.Fatalf("no native = %+v", none.Native)
	}
	for _, tc := range []struct{ name, yaml, problem string }{
		{"none named", "native: {redirect_uris: []}", "redirect_uris"},
		{"no list", "native: {}", "redirect_uris"},
		{"a plain web address", "native: {redirect_uris: ['http://example.com/cb']}", "/native/redirect_uris/0"},
		{"a scheme with no domain", "native: {redirect_uris: ['jobs:/signed-in']}", "/native/redirect_uris/0"},
		{"a fragment", "native: {redirect_uris: ['https://jobs.example.com/app#x']}", "/native/redirect_uris/0"},
		{"twice", "native: {redirect_uris: ['com.example.jobs:/a', 'com.example.jobs:/a']}", "redirect_uris"},
		{"something else", "native: {redirect_uris: ['com.example.jobs:/a'], ios: x}", "native"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte("whisk: 1\nname: jobs\n" + tc.yaml + "\n"))
			if err == nil || !strings.Contains(err.Error(), tc.problem) {
				t.Fatalf("Parse = %v, want a problem naming %s", err, tc.problem)
			}
		})
	}
}
