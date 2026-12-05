package connect

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

type SignIn struct {
	Label        string            `json:"label,omitempty"`
	Authorize    string            `json:"authorize"`
	Token        string            `json:"token"`
	ClientID     string            `json:"client_id"`
	ClientSecret string            `json:"client_secret,omitempty"`
	ClientAuth   string            `json:"client_auth,omitempty"`
	Scopes       []string          `json:"scopes,omitempty"`
	Params       map[string]string `json:"params,omitempty"`
	Revoke       string            `json:"revoke,omitempty"`
}

const (
	ClientAuthBasic = "basic"
	ClientAuthForm  = "form"
)

const (
	MaxScopes       = 50
	MaxScope        = 200
	MaxSignInParams = 4
	MaxParam        = 200
)

var scopeToken = regexp.MustCompile(`^[\x21\x23-\x5B\x5D-\x7E]+$`)

var Label = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 .&'()-]{0,39}$`)

var paramName = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)

var reservedParams = map[string]bool{"response_type": true, "client_id": true, "redirect_uri": true, "scope": true, "state": true, "code_challenge": true, "code_challenge_method": true}

func (s SignIn) withDefaults() SignIn {
	if s.ClientAuth == "" {
		s.ClientAuth = ClientAuthBasic
	}
	s.ClientAuth = strings.ToLower(s.ClientAuth)
	return s
}

func checkSignIn(c Connection, add func(string, string, ...any), tmpl func(string, string, Context)) {
	s := c.Auth.SignIn
	if s == nil {
		return
	}
	if c.Auth.Token != nil {
		add("/auth/sign_in", "a connection signs in or has a token step, not both")
	}
	if len(c.Auth.Headers) == 0 && len(c.Auth.Query) == 0 && len(c.Auth.Body) == 0 {
		add("/auth", "the sign-in's token is never placed; use {token} in a header or query value")
	}
	if s.Label != "" && !Label.MatchString(s.Label) {
		add("/auth/sign_in/label", "the system's name in plain words, up to 40 characters, such as Xero")
	}
	if msg := checkURL(s.Authorize); msg != "" {
		add("/auth/sign_in/authorize", "%s", msg)
	}
	if msg := checkURL(s.Token); msg != "" {
		add("/auth/sign_in/token", "%s", msg)
	}
	if s.Revoke != "" {
		if msg := checkURL(s.Revoke); msg != "" {
			add("/auth/sign_in/revoke", "%s", msg)
		} else if hostOf(s.Revoke) != hostOf(s.Token) {
			add("/auth/sign_in/revoke", "on the token address's own host, %s", hostOf(s.Token))
		}
	}
	if strings.TrimSpace(s.ClientID) == "" {
		add("/auth/sign_in/client_id", "the client ID of the system's app, such as {secret.XERO_CLIENT_ID}")
	} else {
		tmpl("/auth/sign_in/client_id", s.ClientID, Context{})
	}
	if s.ClientSecret != "" {
		tmpl("/auth/sign_in/client_secret", s.ClientSecret, Context{})
	}
	if s.ClientAuth != ClientAuthBasic && s.ClientAuth != ClientAuthForm {
		add("/auth/sign_in/client_auth", "basic or form")
	}
	if len(s.Scopes) > MaxScopes {
		add("/auth/sign_in/scopes", "at most %d scopes", MaxScopes)
	}
	seen := map[string]bool{}
	for i, sc := range s.Scopes {
		if len(sc) > MaxScope || !scopeToken.MatchString(sc) {
			add(fmt.Sprintf("/auth/sign_in/scopes/%d", i), "1 to %d characters without spaces, quotes or backslashes", MaxScope)
		}
		if seen[sc] {
			add(fmt.Sprintf("/auth/sign_in/scopes/%d", i), "%s is listed twice", sc)
		}
		seen[sc] = true
	}
	if len(s.Params) > MaxSignInParams {
		add("/auth/sign_in/params", "at most %d parameters", MaxSignInParams)
	}
	for _, k := range sortedKeys(s.Params) {
		p := "/auth/sign_in/params/" + escapePointer(k)
		switch {
		case !paramName.MatchString(k):
			add(p, "a parameter name: letters, digits, _, . and -")
		case reservedParams[k]:
			add(p, "Whisk sets %s itself", k)
		}
		if v := s.Params[k]; v == "" || len(v) > MaxParam || strings.ContainsAny(v, "\r\n") {
			add(p, "a value of 1 to %d characters on one line", MaxParam)
		}
	}
}

func SignInHash(c Connection) string {
	if c.Auth.SignIn == nil {
		return ""
	}
	b, _ := json.Marshal(c.Auth.SignIn.withDefaults())
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func AuthorizeURL(s SignIn, clientID, redirect, state, verifier string) string {
	q := url.Values{}
	for k, v := range s.Params {
		q.Set(k, v)
	}
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirect)
	if len(s.Scopes) > 0 {
		q.Set("scope", strings.Join(s.Scopes, " "))
	}
	q.Set("state", state)
	q.Set("code_challenge", Challenge(verifier))
	q.Set("code_challenge_method", "S256")
	return s.Authorize + "?" + q.Encode()
}

type Client struct {
	ID     string
	Secret string
}

func RenderClient(s SignIn, env Env) (Client, error) {
	env.Request, env.Token = nil, ""
	id, err := render(s.ClientID, Context{}, env)
	if err != nil {
		return Client{}, err
	}
	out := Client{ID: id}
	if s.ClientSecret != "" {
		if out.Secret, err = render(s.ClientSecret, Context{}, env); err != nil {
			return Client{}, err
		}
	}
	return out, nil
}

func SignInRequest(s SignIn, client Client, to string, form url.Values) TokenRequest {
	s = s.withDefaults()
	f := url.Values{}
	for k, v := range form {
		f[k] = v
	}
	h := http.Header{}
	switch {
	case s.ClientAuth == ClientAuthBasic && client.Secret != "":
		h.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(url.QueryEscape(client.ID)+":"+url.QueryEscape(client.Secret))))
	default:
		f.Set("client_id", client.ID)
		if client.Secret != "" {
			f.Set("client_secret", client.Secret)
		}
	}
	h.Set("Content-Type", "application/x-www-form-urlencoded")
	h.Set("Accept", "application/json")
	return TokenRequest{Method: http.MethodPost, URL: to, Headers: h, Body: []byte(f.Encode())}
}

func ExchangeForm(code, redirect, verifier string) url.Values {
	return url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirect}, "code_verifier": {verifier}}
}

func RenewForm(refresh string) url.Values {
	return url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}}
}

func RevokeForm(refresh string) url.Values {
	return url.Values{"token": {refresh}, "token_type_hint": {"refresh_token"}}
}

type Signed struct {
	Access    string
	Refresh   string
	ExpiresIn int
	Scopes    []string
}

var ErrNoAccessToken = errors.New("the answer has no access token")

func ReadSignIn(body []byte) (Signed, error) {
	var doc struct {
		Access    string          `json:"access_token"`
		Refresh   string          `json:"refresh_token"`
		ExpiresIn json.RawMessage `json:"expires_in"`
		Scope     string          `json:"scope"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return Signed{}, errors.New("the answer is not JSON")
	}
	if doc.Access == "" || strings.ContainsAny(doc.Access, "\r\n") || strings.ContainsAny(doc.Refresh, "\r\n") {
		return Signed{}, ErrNoAccessToken
	}
	out := Signed{Access: doc.Access, Refresh: doc.Refresh, Scopes: strings.Fields(doc.Scope)}
	var n float64
	if json.Unmarshal(doc.ExpiresIn, &n) != nil {
		var s string
		if json.Unmarshal(doc.ExpiresIn, &s) == nil {
			_, _ = fmt.Sscanf(s, "%g", &n)
		}
	}
	if n > 0 {
		out.ExpiresIn = int(min(n, 10*365*86400))
	}
	return out, nil
}

type TokenError struct {
	Error       string `json:"error,omitempty"`
	Code        string `json:"code,omitempty"`
	Trace       string `json:"trace_id,omitempty"`
	Correlation string `json:"correlation_id,omitempty"`
}

var (
	oauthErrorRe = regexp.MustCompile(`^[a-z_]{1,40}$`)
	aadstsRe     = regexp.MustCompile(`^AADSTS\d{1,9}\b`)
	lookupIDRe   = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)
)

func ReadTokenError(body []byte) TokenError {
	var doc struct {
		Error       any `json:"error"`
		Description any `json:"error_description"`
		Trace       any `json:"trace_id"`
		Correlation any `json:"correlation_id"`
	}
	if json.Unmarshal(body, &doc) != nil {
		return TokenError{}
	}
	keep := func(v any, re *regexp.Regexp) string {
		if s, ok := v.(string); ok && re.MatchString(s) {
			return s
		}
		return ""
	}
	desc, _ := doc.Description.(string)
	return TokenError{Error: keep(doc.Error, oauthErrorRe), Code: aadstsRe.FindString(strings.TrimSpace(desc)),
		Trace: keep(doc.Trace, lookupIDRe), Correlation: keep(doc.Correlation, lookupIDRe)}
}

func (e TokenError) String() string {
	parts := []string{}
	for _, p := range []struct{ label, v string }{{"", e.Error}, {"", e.Code}, {"correlation id ", e.Correlation}, {"trace id ", e.Trace}} {
		if p.v != "" {
			parts = append(parts, p.label+p.v)
		}
	}
	return strings.Join(parts, ", ")
}

func (e TokenError) Hint() string {
	switch e.Code {
	case "AADSTS7000215":
		return "Microsoft did not accept the client secret. Check the key holds the secret's Value, not its Secret ID, from the same app registration as the client ID."
	case "AADSTS7000222":
		return "The client secret has expired. Make a new one in the app registration and set it on the app's Keys page."
	case "AADSTS700025", "AADSTS7000218", "AADSTS9002327":
		return "The app registration treats Whisk's callback as a public or single-page client. Add the callback address under the Web platform instead."
	case "AADSTS50011":
		return "Whisk's callback address is not registered with the app. Add it as a redirect address."
	}
	switch e.Error {
	case "invalid_client":
		return "The system did not accept the client ID and secret. Check both keys hold the values from the same app registration, and that the secret has not expired."
	case "unauthorized_client":
		return "The system's app is not allowed to sign people in this way. Check its settings allow the authorization code flow."
	case "invalid_grant":
		return "The system did not accept the sign-in. Sign in again."
	case "invalid_scope":
		return "The system did not accept the permissions the connection asks for. Check the scopes in whisk.yaml."
	}
	return ""
}

func Refused(status int) bool {
	return status == http.StatusBadRequest || status == http.StatusUnauthorized
}

type SignInSummary struct {
	Host    string   `json:"host"`
	Label   string   `json:"label"`
	Scopes  []string `json:"scopes"`
	Revokes bool     `json:"revokes"`
}

func describeSignIn(s *SignIn) *SignInSummary {
	if s == nil {
		return nil
	}
	h := hostOf(s.Authorize)
	scopes := append([]string{}, s.Scopes...)
	label := s.Label
	if label == "" {
		label = h
	}
	return &SignInSummary{Host: h, Label: label, Scopes: scopes, Revokes: s.Revoke != ""}
}
