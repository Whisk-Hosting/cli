package nativeauth

import (
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"strings"
	"testing"
)

func TestValidRedirectURI(t *testing.T) {
	cases := []struct {
		uri  string
		want bool
	}{
		{"https://jobs.example.com/app/signed-in", true},
		{"https://jobs.example.com", true},
		{"https://jobs.example.com:8443/x", false},
		{"https://user@jobs.example.com/x", false},
		{"https://jobs.example.com/x#frag", false},
		{"http://127.0.0.1/callback", true},
		{"http://127.0.0.1:53121/callback", true},
		{"http://[::1]/callback", true},
		{"http://localhost/callback", true},
		{"http://example.com/callback", false},
		{"com.example.jobs:/signed-in", true},
		{"com.example.jobs:/", true},
		{"com.example.jobs://signed-in", false},
		{"com.example.jobs:signed-in", false},
		{"jobs:/signed-in", false},
		{"javascript:/alert(1)", false},
		{"data:/text", false},
		{"file:/etc/passwd", false},
		{"Com.Example.Jobs:/x", false},
		{"com.example.jobs:/x y", false},
		{"", false},
		{"/relative", false},
	}
	for _, c := range cases {
		if got := ValidRedirectURI(c.uri); got != c.want {
			t.Errorf("ValidRedirectURI(%q) = %v, want %v", c.uri, got, c.want)
		}
	}
}

func TestRedirectMatches(t *testing.T) {
	registered := []string{"com.example.jobs:/signed-in", "http://127.0.0.1/callback", "https://jobs.example.com/app"}
	cases := []struct {
		uri  string
		want bool
	}{
		{"com.example.jobs:/signed-in", true},
		{"com.example.jobs:/signed-in/", false},
		{"com.example.other:/signed-in", false},
		{"http://127.0.0.1:61234/callback", true},
		{"http://127.0.0.1/callback", true},
		{"http://127.0.0.1:61234/other", false},
		{"http://localhost:61234/callback", false},
		{"https://jobs.example.com/app", true},
		{"https://jobs.example.com/app?x=1", false},
		{"https://evil.example.com/app", false},
	}
	for _, c := range cases {
		if got := RedirectMatches(registered, c.uri); got != c.want {
			t.Errorf("RedirectMatches(%q) = %v, want %v", c.uri, got, c.want)
		}
	}
}

func challengeOf(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func TestVerifyPKCE(t *testing.T) {
	verifier := strings.Repeat("a", 43)
	cases := []struct {
		name, challenge, verifier string
		want                      bool
	}{
		{"matches", challengeOf(verifier), verifier, true},
		{"another verifier", challengeOf(verifier), strings.Repeat("b", 43), false},
		{"too short", challengeOf("short"), "short", false},
		{"too long", challengeOf(strings.Repeat("a", 129)), strings.Repeat("a", 129), false},
	}
	for _, c := range cases {
		if got := VerifyPKCE(c.challenge, c.verifier); got != c.want {
			t.Errorf("%s: VerifyPKCE = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestProblem(t *testing.T) {
	good := Request{ResponseType: "code", RedirectURI: "com.example.jobs:/signed-in", CodeChallenge: challengeOf(strings.Repeat("v", 50)), Method: "S256", State: "s"}
	with := func(f func(*Request)) Request { r := good; f(&r); return r }
	cases := []struct {
		name string
		req  Request
		code string
	}{
		{"good", good, ""},
		{"a redirect no app could name", with(func(r *Request) { r.RedirectURI = "javascript:alert(1)" }), "invalid_request"},
		{"no redirect", with(func(r *Request) { r.RedirectURI = "" }), "invalid_request"},
		{"token flow", with(func(r *Request) { r.ResponseType = "token" }), "unsupported_response_type"},
		{"plain pkce", with(func(r *Request) { r.Method = "plain" }), "invalid_request"},
		{"no pkce", with(func(r *Request) { r.Method = ""; r.CodeChallenge = "" }), "invalid_request"},
		{"bad challenge", with(func(r *Request) { r.CodeChallenge = "short" }), "invalid_request"},
	}
	for _, c := range cases {
		code := ""
		if e := Problem(c.req); e != nil {
			code = e.Code
		}
		if code != c.code {
			t.Errorf("%s: Problem = %q; want %q", c.name, code, c.code)
		}
	}
}

func TestParseValuesRoundTrip(t *testing.T) {
	q := url.Values{"response_type": {"code"}, "client_id": {"jobs"}, "redirect_uri": {"com.example.jobs:/signed-in"},
		"code_challenge": {"c"}, "code_challenge_method": {"S256"}, "state": {"s"}, "__whisk_code": {"x"}}
	got := Parse(q).Values()
	q.Del("__whisk_code")
	if got.Encode() != q.Encode() {
		t.Errorf("Values = %s, want %s", got.Encode(), q.Encode())
	}
}

func TestRedirectWith(t *testing.T) {
	cases := []struct{ uri, want string }{
		{"com.example.jobs:/signed-in", "com.example.jobs:/signed-in?code=c&state=s"},
		{"http://127.0.0.1:5000/cb?x=1", "http://127.0.0.1:5000/cb?x=1&code=c&state=s"},
	}
	for _, c := range cases {
		if got := RedirectWith(c.uri, url.Values{"code": {"c"}, "state": {"s"}, "empty": {""}}); got != c.want {
			t.Errorf("RedirectWith(%q) = %q, want %q", c.uri, got, c.want)
		}
	}
}

func TestAccess(t *testing.T) {
	cases := []struct {
		bearer, rest string
		ok           bool
	}{
		{"whsk_app_v1.abc.def", "v1.abc.def", true},
		{"whsk_app_", "", false},
		{"whsk_agent_x", "", false},
		{"v1.abc.def", "", false},
	}
	for _, c := range cases {
		rest, ok := Access(c.bearer)
		if rest != c.rest || ok != c.ok {
			t.Errorf("Access(%q) = %q, %v; want %q, %v", c.bearer, rest, ok, c.rest, c.ok)
		}
	}
}
