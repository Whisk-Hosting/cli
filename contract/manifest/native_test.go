package manifest

import (
	"strings"
	"testing"
)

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
		{"nothing", "native: {}", "native"},
		{"a web origin", "native: {origins: ['https://example.com']}", "/native/origins/0"},
		{"an origin with a path", "native: {origins: ['capacitor://localhost/app']}", "/native/origins/0"},
		{"a bundle ID alone", "native: {apple_apps: ['com.example.jobs']}", "/native/apple_apps/0"},
		{"an android app with no fingerprint", "native: {android_apps: [{package: com.example.jobs, sha256: []}]}", "android_apps"},
		{"a short fingerprint", "native: {android_apps: [{package: com.example.jobs, sha256: ['AB:CD']}]}", "android_apps"},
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

func TestNativeAppsOnly(t *testing.T) {
	fp := strings.TrimSuffix(strings.Repeat("AB:", 32), ":")
	m, err := Parse([]byte("whisk: 1\nname: jobs\nnative:\n  origins: ['capacitor://localhost', 'http://tauri.localhost']\n  apple_apps: ['ABCDE12345.com.example.jobs']\n  android_apps: [{package: com.example.jobs, sha256: ['" + fp + "']}]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Native.Origins) != 2 || m.Native.AppleApps[0] != "ABCDE12345.com.example.jobs" || m.Native.AndroidApps[0].Fingerprints[0] != fp {
		t.Fatalf("native = %+v", m.Native)
	}
}
