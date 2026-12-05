package nativeauth

import (
	"strings"
	"testing"
)

func TestValidOrigin(t *testing.T) {
	for origin, want := range map[string]bool{
		"capacitor://localhost":     true,
		"tauri://localhost":         true,
		"http://tauri.localhost":    true,
		"https://localhost":         true,
		"http://localhost:5173":     true,
		"ionic://localhost":         true,
		"https://example.com":       false,
		"http://jobs.example.com":   false,
		"capacitor://localhost/":    false,
		"capacitor://localhost?x=1": false,
		"file://localhost":          false,
		"javascript://x":            false,
		"capacitor:localhost":       false,
		"capacitor://":              false,
		"null":                      false,
		"http://localhost:abc":      false,
	} {
		if got := ValidOrigin(origin); got != want {
			t.Errorf("ValidOrigin(%q) = %v, want %v", origin, got, want)
		}
	}
}

func TestValidAppIDs(t *testing.T) {
	cases := []struct {
		valid func(string) bool
		in    string
		want  bool
	}{
		{ValidAppleApp, "ABCDE12345.com.example.jobs", true},
		{ValidAppleApp, "abcde12345.com.example.jobs", false},
		{ValidAppleApp, "com.example.jobs", false},
		{ValidAndroidPackage, "com.example.jobs", true},
		{ValidAndroidPackage, "jobs", false},
		{ValidAndroidPackage, "com.1example", false},
		{ValidFingerprint, strings.TrimSuffix(strings.Repeat("ab:", 32), ":"), true},
		{ValidFingerprint, strings.Repeat("AB", 32), false},
	}
	for _, c := range cases {
		if got := c.valid(c.in); got != c.want {
			t.Errorf("%q: %v, want %v", c.in, got, c.want)
		}
	}
}

func TestOriginListed(t *testing.T) {
	listed := []string{"capacitor://localhost"}
	if !OriginListed(listed, "Capacitor://LOCALHOST") || OriginListed(listed, "tauri://localhost") || OriginListed(listed, "") {
		t.Error("OriginListed")
	}
}

func TestAppLinkFiles(t *testing.T) {
	if got := string(AppleAssociation([]string{"ABCDE12345.com.example.jobs"})); got != `{"applinks":{"details":[{"appIDs":["ABCDE12345.com.example.jobs"],"components":[{"/":"*"}]}]}}` {
		t.Errorf("apple: %s", got)
	}
	got := string(AssetLinks([]AndroidApp{{Package: "com.example.jobs", Fingerprints: []string{"ab:cd"}}}))
	if got != `[{"relation":["delegate_permission/common.handle_all_urls"],"target":{"namespace":"android_app","package_name":"com.example.jobs","sha256_cert_fingerprints":["AB:CD"]}}]` {
		t.Errorf("android: %s", got)
	}
}
