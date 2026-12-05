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

const (
	IssuerPath    = "/.whisk/oauth"
	AuthorizePath = IssuerPath + "/authorize"
	TokenPath     = IssuerPath + "/token"
	RevokePath    = IssuerPath + "/revoke"
	MetadataPath  = "/.well-known/oauth-authorization-server" + IssuerPath
	MetadataAlias = IssuerPath + "/.well-known/oauth-authorization-server"
)

const (
	AccessPrefix  = "whsk_app_"
	RefreshPrefix = "whsk_renew_"
)

const MaxRedirectURIs = 10

var scheme = regexp.MustCompile(`^[a-z][a-z0-9+-]*(\.[a-z0-9+-]+)+$`)

func isLoopback(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "[::1]":
		return true
	}
	return false
}

type uri struct {
	scheme, authority, host, port, path, query string
	hasAuthority, hasUser, hasFragment         bool
}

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

func splitPort(authority string) (host, port string) {
	if strings.HasPrefix(authority, "[") {
		end := strings.Index(authority, "]") + 1
		rest, _ := strings.CutPrefix(authority[max(end, 0):], ":")
		return authority[:max(end, 0)], rest
	}
	h, p, _ := strings.Cut(authority, ":")
	return h, p
}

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

func RedirectMatches(registered []string, requested string) bool {
	req, _ := split(requested)
	return ValidRedirectURI(requested) && slices.ContainsFunc(registered, func(r string) bool {
		reg, _ := split(r)
		return r == requested || reg.scheme == "http" && req.scheme == "http" && isLoopback(reg.host) &&
			strings.EqualFold(reg.host, req.host) && reg.path == req.path && reg.query == req.query
	})
}

func ValidChallenge(c string) bool {
	if len(c) != 43 {
		return false
	}
	_, err := base64.RawURLEncoding.DecodeString(c)
	return err == nil
}

func VerifyPKCE(challenge, verifier string) bool {
	if len(verifier) < 43 || len(verifier) > 128 {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	got := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(got), []byte(challenge)) == 1
}

type Error struct {
	Code        string `json:"error"`
	Description string `json:"error_description,omitempty"`
}

type Request struct {
	ResponseType  string
	ClientID      string
	RedirectURI   string
	CodeChallenge string
	Method        string
	State         string
}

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

func (a Request) Values() url.Values {
	return present(url.Values{
		"response_type": {a.ResponseType}, "client_id": {a.ClientID}, "redirect_uri": {a.RedirectURI},
		"code_challenge": {a.CodeChallenge}, "code_challenge_method": {a.Method}, "state": {a.State},
	})
}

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

func RedirectWith(redirectURI string, params url.Values) string {
	base, fragment, _ := strings.Cut(redirectURI, "#")
	sep := map[bool]string{true: "&", false: "?"}[strings.Contains(base, "?")]
	tail := map[bool]string{true: "#" + fragment, false: ""}[fragment != ""]
	return base + sep + present(params).Encode() + tail
}

func Access(bearer string) (string, bool) {
	rest, ok := strings.CutPrefix(bearer, AccessPrefix)
	if !ok || rest == "" {
		return "", false
	}
	return rest, true
}

func Issuer(origin string) string { return origin + IssuerPath }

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
