// Package nativeauth is how a phone or desktop app signs its people in to a Whisk app (CONTRACT.md
// §4, CADDY.md §5.1 "Phone and desktop apps"): OAuth 2.1 authorization code with PKCE (RFC 8252, native apps),
// answered by the edge on the app's own address. The person signs in on Whisk's pages in the
// system browser, the app gets a code at a redirect URI its manifest names, and trades it for an
// access token it sends as a bearer and a refresh token that renews it. This package decides
// what a redirect URI may be, whether a request's matches one the manifest names, the PKCE check,
// the token shapes and the authorization server's metadata.
package nativeauth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// The paths the edge answers on every app's address. The issuer is the app's address with
// IssuerPath, so its metadata (RFC 8414 §3) sits at MetadataPath, which no app's own
// authorization server answers, and at MetadataAlias for a client that appends the well-known
// path to the issuer.
const (
	IssuerPath    = "/.whisk/oauth"
	AuthorizePath = IssuerPath + "/authorize"
	TokenPath     = IssuerPath + "/token"
	RevokePath    = IssuerPath + "/revoke"
	MetadataPath  = "/.well-known/oauth-authorization-server" + IssuerPath
	MetadataAlias = IssuerPath + "/.well-known/oauth-authorization-server"
)

// AccessPrefix starts an access token, RefreshPrefix a refresh token. The edge takes an
// Authorization: Bearer carrying AccessPrefix as the person's sign-in on this address, and never
// passes it to the app.
const (
	AccessPrefix  = "whsk_app_"
	RefreshPrefix = "whsk_renew_"
)

// MaxRedirectURIs is how many redirect URIs native.redirect_uris may name.
const MaxRedirectURIs = 10

// scheme is a private-use URI scheme as RFC 8252 §7.1 asks for one: a reverse domain name the
// app's developer controls, so it has a dot.
var scheme = regexp.MustCompile(`^[a-z][a-z0-9+-]*(\.[a-z0-9+-]+)+$`)

// isLoopback reports whether a host is the person's own computer (RFC 8252 §7.3).
func isLoopback(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "[::1]":
		return true
	}
	return false
}

// uri is a URI split into the parts a redirect URI is judged by (RFC 3986 §3), read without
// net/url, which reads the environment.
type uri struct {
	scheme, authority, host, port, path, query string
	hasAuthority, hasUser, hasFragment         bool
}

// split reads raw as a URI. ok is false when it has no scheme.
func split(raw string) (uri, bool) {
	scheme, rest, found := strings.Cut(raw, ":")
	if !found || scheme == "" || scheme != strings.ToLower(scheme) {
		return uri{}, false
	}
	beforeFragment, _, hasFragment := strings.Cut(rest, "#")
	hier, query, _ := strings.Cut(beforeFragment, "?")
	afterSlashes, hasAuthority := strings.CutPrefix(hier, "//")
	authority, path := splitAuthority(afterSlashes, hasAuthority, hier)
	host, port := splitPort(authority)
	return uri{
		scheme: scheme, authority: authority, host: host, port: port, path: path, query: query,
		hasAuthority: hasAuthority, hasUser: strings.Contains(authority, "@"), hasFragment: hasFragment,
	}, true
}

func splitAuthority(afterSlashes string, hasAuthority bool, hier string) (authority, path string) {
	if !hasAuthority {
		return "", hier
	}
	i := strings.Index(afterSlashes, "/")
	if i < 0 {
		return afterSlashes, ""
	}
	return afterSlashes[:i], afterSlashes[i:]
}

// splitPort is an authority's host and port; an IPv6 host keeps its brackets.
func splitPort(authority string) (host, port string) {
	if strings.HasPrefix(authority, "[") {
		end := strings.Index(authority, "]") + 1
		rest, _ := strings.CutPrefix(authority[max(end, 0):], ":")
		return authority[:max(end, 0)], rest
	}
	h, p, _ := strings.Cut(authority, ":")
	return h, p
}

// ValidRedirectURI says whether a manifest may name this redirect URI: https with a host (a
// universal link or app link), http on a loopback address (a desktop app listening on the
// person's computer), or a private-use scheme named for a reverse domain (com.example.jobs:/done).
// Never a fragment or user information.
func ValidRedirectURI(raw string) bool {
	u, ok := split(raw)
	if !ok || u.hasFragment || u.hasUser || strings.ContainsAny(raw, "# \t\r\n\\") {
		return false
	}
	switch u.scheme {
	case "https":
		return u.hasAuthority && u.host != "" && u.port == ""
	case "http":
		return u.hasAuthority && isLoopback(u.host) && digits(u.port)
	}
	return !u.hasAuthority && strings.HasPrefix(u.path, "/") && scheme.MatchString(u.scheme)
}

func digits(s string) bool {
	return strings.Trim(s, "0123456789") == ""
}

// RedirectMatches says whether the URI a request names is one the manifest names. A loopback URI
// matches whatever port it names, because a desktop app picks a free port each time (RFC 8252
// §7.3); every other URI matches exactly.
func RedirectMatches(registered []string, requested string) bool {
	req, _ := split(requested)
	return ValidRedirectURI(requested) && slices.ContainsFunc(registered, func(r string) bool {
		reg, _ := split(r)
		return r == requested || reg.scheme == "http" && req.scheme == "http" && isLoopback(reg.host) &&
			strings.EqualFold(reg.host, req.host) && reg.path == req.path && reg.query == req.query
	})
}

// ValidChallenge says whether a code challenge looks like an S256 one: 43 base64url characters.
func ValidChallenge(c string) bool {
	if len(c) != 43 {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(c)
	return err == nil
}

// VerifyPKCE checks a code verifier against the S256 challenge stored with the code.
func VerifyPKCE(challenge, verifier string) bool {
	if len(verifier) < 43 || len(verifier) > 128 {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	got := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(got), []byte(challenge)) == 1
}

// Error is an OAuth error as RFC 6749 §5.2 writes it.
type Error struct {
	Code        string `json:"error"`
	Description string `json:"error_description,omitempty"`
}

// Request is what /.whisk/oauth/authorize is asked.
type Request struct {
	ResponseType  string
	ClientID      string
	RedirectURI   string
	CodeChallenge string
	Method        string
	State         string
}

// Parse reads an authorization request's parameters.
func Parse(q url.Values) Request {
	return Request{
		ResponseType:  q.Get("response_type"),
		ClientID:      q.Get("client_id"),
		RedirectURI:   q.Get("redirect_uri"),
		CodeChallenge: q.Get("code_challenge"),
		Method:        q.Get("code_challenge_method"),
		State:         q.Get("state"),
	}
}

// Values writes the request back as parameters, for the return from the sign-in.
func (a Request) Values() url.Values {
	return present(url.Values{
		"response_type": {a.ResponseType}, "client_id": {a.ClientID}, "redirect_uri": {a.RedirectURI},
		"code_challenge": {a.CodeChallenge}, "code_challenge_method": {a.Method}, "state": {a.State},
	})
}

// present is the parameters with a value.
func present(v url.Values) url.Values {
	return maps.Collect(func(yield func(string, []string) bool) {
		for _, k := range slices.Sorted(maps.Keys(v)) {
			kept := nonEmpty(v[k])
			if len(kept) > 0 && !yield(k, kept) {
				return
			}
		}
	})
}

func nonEmpty(vs []string) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, s := range vs {
			if s != "" && !yield(s) {
				return
			}
		}
	})
}

// Problem is what is wrong with an authorization request before anyone signs in, or nil: a
// redirect URI no app could name, or a request that is not authorization code with S256 PKCE.
// client_id is free: the app is the only client of its own address, so any name the app gives
// itself is taken. Whether the app names the redirect URI is the control plane's to say.
func Problem(a Request) *Error {
	switch {
	case !ValidRedirectURI(a.RedirectURI):
		return &Error{Code: "invalid_request", Description: "redirect_uri must be one the app's whisk.yaml names under native.redirect_uris."}
	case a.ResponseType != "code":
		return &Error{Code: "unsupported_response_type", Description: "Only response_type=code is supported."}
	case a.Method != "S256":
		return &Error{Code: "invalid_request", Description: "PKCE with code_challenge_method=S256 is required."}
	case !ValidChallenge(a.CodeChallenge):
		return &Error{Code: "invalid_request", Description: "code_challenge must be the S256 challenge: 43 base64url characters."}
	}
	return nil
}

// RedirectWith is the redirect URI with the parameters added to its query.
func RedirectWith(redirectURI string, params url.Values) string {
	base, fragment, _ := strings.Cut(redirectURI, "#")
	sep := map[bool]string{true: "&", false: "?"}[strings.Contains(base, "?")]
	tail := map[bool]string{true: "#" + fragment, false: ""}[fragment != ""]
	return base + sep + present(params).Encode() + tail
}

// Access is the bearer value an access token carries after AccessPrefix, and whether it has the
// prefix at all.
func Access(bearer string) (string, bool) {
	rest, ok := strings.CutPrefix(bearer, AccessPrefix)
	if !ok || rest == "" {
		return "", false
	}
	return rest, true
}

// Issuer is the issuer an app's address names.
func Issuer(origin string) string { return origin + IssuerPath }

// Metadata is the app's authorization server metadata (RFC 8414), its issuer the app's address
// (origin) with IssuerPath, so an OAuth library finds every endpoint from it.
func Metadata(origin string) map[string]any {
	return map[string]any{
		"issuer":                                         Issuer(origin),
		"authorization_endpoint":                         origin + AuthorizePath,
		"token_endpoint":                                 origin + TokenPath,
		"revocation_endpoint":                            origin + RevokePath,
		"response_types_supported":                       []string{"code"},
		"response_modes_supported":                       []string{"query"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":               []string{"S256"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"revocation_endpoint_auth_methods_supported":     []string{"none"},
		"authorization_response_iss_parameter_supported": true,
	}
}
