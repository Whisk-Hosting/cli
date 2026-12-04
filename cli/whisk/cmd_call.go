package whisk

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/whisk-run/contract/endpoints"
	werrors "github.com/whisk-run/contract/errors"
	"github.com/whisk-run/contract/run/runhttp"
	"github.com/whisk-run/contract/tokensig"

	"github.com/whisk-run/cli/internal/api"
	"github.com/whisk-run/cli/internal/output"
)

// whisk call sends one request to the app's own address as the person the agent acts for
// (CLI.md §5.9, CONTROL-PLANE.md §4.4 "An agent in an app"). The CLI adds the credential, so an
// agent never writes its token into a request of its own, and it goes only to the app's address.

// callAnswerLimit is the most of an answer the CLI reads.
const callAnswerLimit = 10 << 20

// agentCredentialPrefix starts the credentials the app's address accepts.
const agentCredentialPrefix = "whsk_agent_"

// callMethods are the methods whisk call sends.
var callMethods = map[string]bool{"GET": true, "HEAD": true, "OPTIONS": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}

// callTarget joins the app's address and a path, refusing anything that would leave the
// address: a full URL, a scheme-relative path or a host of its own. Pure.
func callTarget(base, path string) (*url.URL, error) {
	invalid := func(why string) error {
		return output.New("INVALID_REQUEST", why, "Pass a path on the app that starts with /, such as /cms/api/pages?limit=5.", map[string]any{"path": path})
	}
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.Contains(path, `\`) {
		return nil, invalid(fmt.Sprintf("%q is not a path on the app: whisk call reaches only the app's own address.", path))
	}
	b, err := url.Parse(base)
	if err != nil || b.Host == "" || (b.Scheme != "https" && b.Scheme != "http") {
		return nil, output.New("PLATFORM_UNAVAILABLE", fmt.Sprintf("The platform gave the app no usable address (%q).", base), "Retry; run whisk status to see the app's address.", map[string]any{"url": base})
	}
	p, err := url.Parse(path)
	if err != nil {
		return nil, invalid(fmt.Sprintf("%q is not a path the CLI can send: %s.", path, err.Error()))
	}
	origin := &url.URL{Scheme: b.Scheme, Host: b.Host}
	u := origin.ResolveReference(p)
	if u.Scheme != b.Scheme || u.Host != b.Host {
		return nil, invalid(fmt.Sprintf("%q leaves the app's address.", path))
	}
	if prefix := strings.TrimRight(b.Path, "/"); prefix != "" {
		u.Path, u.RawPath = prefix+u.Path, ""
		if p.RawPath != "" {
			u.RawPath = strings.TrimRight(b.EscapedPath(), "/") + u.EscapedPath()
		}
	}
	return u, nil
}

// callHeaders reads --header values, refusing ones the CLI sets itself. Pure.
func callHeaders(raw []string) (http.Header, error) {
	h := http.Header{}
	for _, line := range raw {
		name, value, ok := strings.Cut(line, ":")
		name = strings.TrimSpace(name)
		if !ok || name == "" || strings.ContainsAny(name, " \t") {
			return nil, output.New("INVALID_REQUEST", fmt.Sprintf("%q is not a header.", line), `Pass each header as --header "Name: value".`, map[string]any{"header": line})
		}
		switch strings.ToLower(name) {
		case "authorization", "cookie", "host":
			return nil, output.New("INVALID_REQUEST", "whisk call sets "+name+" itself.", "Drop the --header for "+name+"; the CLI sends your Whisk credential.", map[string]any{"header": name})
		}
		h.Add(name, strings.TrimSpace(value))
	}
	return h, nil
}

// isJSONType reports whether a Content-Type is JSON. Pure.
func isJSONType(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(strings.SplitN(ct, ";", 2)[0]))
	return ct == "application/json" || strings.HasSuffix(ct, "+json")
}

// callAnswer is the app's answer as the CLI reports it.
type callAnswer struct {
	Status      int
	ContentType string
	RequestID   string
	Location    string
	Body        []byte
	Truncated   bool
}

// bodyValue is the answer's body for JSON output: the JSON itself when it is JSON, else text.
func (a callAnswer) bodyValue() any {
	if len(a.Body) == 0 {
		return nil
	}
	if isJSONType(a.ContentType) && !a.Truncated && json.Valid(a.Body) {
		return json.RawMessage(a.Body)
	}
	return string(a.Body)
}

// platformRefusal reads a Whisk error the edge answered in front of the app (an agent not let
// in, an app that cannot wake): the standard body with a catalogued code and its docs link.
// nil for anything the app itself answered. Pure.
func platformRefusal(a callAnswer) *output.Error {
	if a.Status < 400 || !isJSONType(a.ContentType) {
		return nil
	}
	var b werrors.Body
	if json.Unmarshal(a.Body, &b) != nil || b.Error.Code == "" {
		return nil
	}
	if _, known := werrors.Lookup(b.Error.Code); !known || b.Error.Docs != werrors.DocsBase+b.Error.Code {
		return nil
	}
	return &output.Error{Code: b.Error.Code, Message: b.Error.Message, Fix: b.Error.Fix, Docs: b.Error.Docs, Details: b.Error.Details, Status: a.Status}
}

// callOutcome is what an answer means for the command: nil for a 2xx, the edge's refusal as
// itself, and CALL_FAILED with the app's answer for anything else. Pure.
func callOutcome(method string, u *url.URL, a callAnswer) error {
	if a.Status >= 200 && a.Status < 300 {
		return nil
	}
	if e := platformRefusal(a); e != nil {
		return e
	}
	details := map[string]any{"status": a.Status, "method": method, "url": u.String(), "body": a.bodyValue()}
	if a.RequestID != "" {
		details["request_id"] = a.RequestID
	}
	if a.Location != "" {
		details["location"] = a.Location
	}
	fix := "Read the app's answer in details.body, correct the request and send it again. whisk logs --since 10m shows the app's side of it."
	if a.Status >= 300 && a.Status < 400 {
		fix = "The app answered with a redirect, which whisk call does not follow. Send the request to the path in details.location if it is the app's own."
	}
	return &output.Error{Code: "CALL_FAILED", Message: fmt.Sprintf("The app answered %s %s with %d %s.", method, u.Path, a.Status, http.StatusText(a.Status)),
		Fix: fix, Docs: werrors.DocsBase + "CALL_FAILED", Details: details, Status: a.Status}
}

// callCredential is the token whisk call sends, and for a whisk login the key of this computer
// that signs each request, refusing a token the app's address would not accept so the agent
// learns why before anything is sent. A login reaches the app only for an owner of its
// business; the edge decides that.
func (s *session) callCredential() (string, ed25519.PrivateKey, error) {
	cred, ok, err := s.credential()
	if err != nil {
		return "", nil, err
	}
	if !ok || cred.Token == "" {
		return "", nil, output.New("AUTH_REQUIRED", "No token for profile "+s.profile+".", "Run whisk login, or set WHISK_TOKEN to your agent identity's credential or a token from whisk agent-token create.", map[string]any{"profile": s.profile})
	}
	if !strings.HasPrefix(cred.Token, agentCredentialPrefix) {
		return "", nil, output.New("TOKEN_SCOPE", "Only a whisk login or an agent's credential reaches an app as its person; this token is neither.",
			"Run whisk login, or set WHISK_TOKEN to an agent identity's credential, or ask the person to run whisk agent-token create --label \"<agent>\" and set it as WHISK_TOKEN.", nil)
	}
	if cred.PrivateKey == "" || s.env.Getenv("WHISK_TOKEN") != "" {
		return cred.Token, nil, nil
	}
	key, err := tokensig.ParsePrivate(cred.PrivateKey)
	if err != nil {
		return "", nil, output.New("AUTH_REQUIRED", "The key stored with profile "+s.profile+"'s token cannot be read: "+err.Error()+".",
			"Run whisk login again on this computer.", map[string]any{"profile": s.profile})
	}
	return cred.Token, key, nil
}

// appAddress is the address of the app's environment: production unless --env names another.
func (s *session) appAddress(client *api.Client, org, app, env string) (string, string, error) {
	if env == "" || env == "production" {
		a, err := api.Call(s.ctx, client, endpoints.GetApp, org, app)
		if err != nil {
			return "", "", wrap(err)
		}
		return a.URL, "production", nil
	}
	envs, err := api.All(s.ctx, client, endpoints.ListEnvironments, org, app)
	if err != nil {
		return "", "", wrap(err)
	}
	names := make([]string, 0, len(envs))
	for _, e := range envs {
		if e.Name == env || e.Name == "preview:"+env {
			return e.URL, e.Name, nil
		}
		names = append(names, e.Name)
	}
	return "", "", output.New("NOT_FOUND", fmt.Sprintf("%s/%s has no environment %q.", org, app, env), "Pass one of: "+strings.Join(names, ", ")+".", map[string]any{"environment": env, "environments": names})
}

func callCmd(s *session) *cobra.Command {
	var data, environment, batch, outFile string
	var headers []string
	var timeout time.Duration
	var parallel int
	c := &cobra.Command{
		Aliases: []string{"request"},
		Use:     "call <METHOD> <path> [--data '<json>' | --data @file.json | --data -] [--header 'Name: value'] [--env name] | call --batch <file.ndjson | -> [--parallel n]",
		Short:   "Send a request to the app's own API as the person you act for",
		Long: `Sends one request to the app's own address with your Whisk credential, so you use the app's
API exactly as the person you act for may: read and change its pages, records and settings
through the app, never its database. The edge lets you in with that person's grants, removes
the credential and tells the app which agent sent it, and the app records the change as theirs.

The credential goes only to the app's address and is never printed. It is your whisk login,
signed on this computer, when the person is an owner of the app's business; otherwise an
agent's credential (WHISK_TOKEN from an agent identity, or from whisk agent-token create). An
agent identity needs read for GET and change for anything else. --data sends a body: JSON text,
@file to read a file, or - for stdin; JSON goes as application/json unless --header sets a
Content-Type. Redirects are not followed. The app's address is remembered on this computer for
an hour, so each call is one request to the app.

--batch sends many requests in one run over one connection, much faster than one whisk call
each: a file (or - for stdin) with one JSON request per line, {"method", "path", "data",
"headers"}, where data is the JSON body. It prints one JSON line per request, in the order
given: {line, method, path, status, body, request_id}, or {line, method, path, error} for one
that failed, then the summary. --parallel sends up to 8 at once; leave it at 1 when a later
request needs an earlier one made first.

Prints the app's answer. --json prints {status, url, body, request_id}, with body as JSON when
the app answered JSON. An answer outside 2xx is CALL_FAILED with the answer in details; the
edge's own refusals keep their code (AGENT_CATEGORY, TOKEN_SCOPE, TOKEN_SIGNATURE, FORBIDDEN_ROLE).`,
		Example: `  whisk call GET /cms/api/product-pages?limit=5
  whisk call PATCH /cms/api/product-pages/4 --data @page.json
  whisk call --batch contacts.ndjson --parallel 4`,
		Args: cobra.RangeArgs(0, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if batch != "" {
				if len(args) != 0 || data != "" || len(headers) != 0 {
					return output.New("INVALID_REQUEST", "--batch takes its requests from its file, not from the command line.", "Put each request's method, path, data and headers on its own line of the file, or drop --batch to send one.", nil)
				}
				return s.callBatch(batch, environment, timeout, parallel)
			}
			if len(args) != 2 {
				return output.New("INVALID_REQUEST", "whisk call needs a method and a path.", "Pass them as whisk call GET /path, or send many with --batch file.ndjson.", map[string]any{"args": args})
			}
			method := strings.ToUpper(args[0])
			if !callMethods[method] {
				return output.New("INVALID_REQUEST", fmt.Sprintf("%q is not a method whisk call sends.", args[0]), "Pass GET, POST, PUT, PATCH, DELETE, HEAD or OPTIONS.", map[string]any{"method": args[0]})
			}
			if timeout <= 0 || timeout > 10*time.Minute {
				return output.New("INVALID_REQUEST", "--timeout must be more than 0 and at most 10m.", "Pass a duration such as 60s.", map[string]any{"timeout": timeout.String()})
			}
			header, err := callHeaders(headers)
			if err != nil {
				return err
			}
			body, err := s.callBody(data, header)
			if err != nil {
				return err
			}
			token, key, err := s.callCredential()
			if err != nil {
				return err
			}
			client, org, app, err := s.appClient()
			if err != nil {
				return err
			}
			addr := s.callResolver(client, org, app, environment)
			hc := callHTTPClient(timeout)
			u, envName, a, err := s.callOnce(addr, hc, method, args[1], header, body, token, key, timeout)
			if err != nil {
				return err
			}
			if err := callOutcome(method, u, a); err != nil {
				return err
			}
			return s.callAnswered(outFile, org, app, envName, method, u.String(), a)
		},
	}
	c.Flags().StringVar(&data, "data", "", "the body: JSON text, @file to read a file, or - for stdin (or --body)")
	c.Flags().StringVarP(&outFile, "output", "o", "", "save the answer's body to this file instead of printing it")
	// --body is --data by another name, the word other HTTP tools use.
	c.Flags().SetNormalizeFunc(bodyIsData)
	c.Flags().StringArrayVar(&headers, "header", nil, `a header to send, "Name: value"; repeatable`)
	c.Flags().StringVar(&environment, "env", "", "the environment; production when omitted")
	c.Flags().DurationVar(&timeout, "timeout", 60*time.Second, "how long to wait for each answer, a sleeping app's wake included")
	c.Flags().StringVar(&batch, "batch", "", "a file of requests, one JSON object per line, or - for stdin")
	c.Flags().IntVar(&parallel, "parallel", 1, "with --batch, how many requests to send at once, 1 to 8")
	return c
}

// callBody reads --data and sets its Content-Type, checking JSON before anything is sent.
func (s *session) callBody(data string, header http.Header) ([]byte, error) {
	if data == "" {
		return nil, nil
	}
	body := []byte(data)
	if from, ok := strings.CutPrefix(data, "@"); ok || data == "-" {
		if data == "-" {
			from = "-"
		}
		raw, err := s.readInput(from)
		if err != nil {
			return nil, output.New("INVALID_REQUEST", "The body could not be read: "+err.Error(), "Check the path after @, relative to the working directory.", map[string]any{"data": data})
		}
		body = decodeText(raw)
	}
	if header.Get("Content-Type") == "" {
		header.Set("Content-Type", "application/json")
	}
	if isJSONType(header.Get("Content-Type")) && !json.Valid(body) {
		return nil, output.New("INVALID_REQUEST", "The body is not valid JSON.", "Fix the JSON, or set another type with --header \"Content-Type: ...\".", map[string]any{"data": data})
	}
	return body, nil
}

// sendCall sends the request with the credential, signed with key for a whisk login, and reads
// the answer, within the deadline.
func (s *session) sendCall(hc *http.Client, method string, u *url.URL, header http.Header, body []byte, token string, key ed25519.PrivateKey, timeout time.Duration) (callAnswer, bool, error) {
	ctx, cancel := context.WithTimeout(s.ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil {
		return callAnswer{}, false, output.New("INVALID_REQUEST", "The request could not be made: "+err.Error(), "Check the path.", nil)
	}
	req.Header = header.Clone()
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if key != nil {
		req.Header.Set(tokensig.Header, tokensig.Sign(key, method, req.URL.RequestURI(), time.Now(), body, token))
	}
	req.Header.Set("User-Agent", "whisk-cli/"+Version)
	resp, err := hc.Do(req)
	if err != nil {
		var ne net.Error
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
			return callAnswer{}, false, output.New("PLATFORM_UNAVAILABLE", fmt.Sprintf("%s %s had no answer within %s.", method, u.Path, timeout),
				"Check whether it was made before sending it again (a GET of the same record); raise --timeout for a slow route, or read whisk logs --since 10m.", map[string]any{"url": u.String(), "timeout": timeout.String()})
		}
		return callAnswer{}, unreached(err), output.New("PLATFORM_UNAVAILABLE", "The app's address could not be reached: "+err.Error(), "Retry with backoff; run whisk status to see the app.", map[string]any{"url": u.String()})
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, callAnswerLimit+1))
	if err != nil {
		return callAnswer{}, false, output.New("PLATFORM_UNAVAILABLE", "The app's answer was cut off: "+err.Error(), "Send the request again; check first whether a change was made.", map[string]any{"url": u.String(), "status": resp.StatusCode})
	}
	a := callAnswer{Status: resp.StatusCode, ContentType: resp.Header.Get("Content-Type"), RequestID: resp.Header.Get("X-Whisk-Request-Id"), Location: resp.Header.Get("Location"), Body: raw}
	if len(raw) > callAnswerLimit {
		a.Body, a.Truncated = raw[:callAnswerLimit], true
	}
	return a, false, nil
}

// callHTTPClient is the client every request of one run goes through, so a batch keeps one
// connection to the app (two requests at once share it over HTTP/2). Redirects are not followed.
func callHTTPClient(timeout time.Duration) *http.Client {
	hc := runhttp.Client(timeout)
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return hc
}

// unreached reports whether a request failed before anything reached the address: its name did
// not resolve, nothing accepted the connection, or the certificate was for another name. Pure.
func unreached(err error) bool {
	var dns *net.DNSError
	var op *net.OpError
	var host x509.HostnameError
	var unknown x509.UnknownAuthorityError
	var verify *tls.CertificateVerificationError
	return errors.As(err, &dns) || (errors.As(err, &op) && op.Op == "dial") ||
		errors.As(err, &host) || errors.As(err, &unknown) || errors.As(err, &verify)
}

// callOnce sends one request to the app's address, remembered or asked for. When a remembered
// address seems stale (callAddressStale) it asks the platform again and, only if the address
// has changed, sends the request there.
func (s *session) callOnce(res *callAddressResolver, hc *http.Client, method, path string, header http.Header, body []byte, token string, key ed25519.PrivateKey, timeout time.Duration) (*url.URL, string, callAnswer, error) {
	base, envName, cached, err := res.address()
	if err != nil {
		return nil, "", callAnswer{}, err
	}
	u, err := callTarget(base, path)
	if err != nil {
		return nil, "", callAnswer{}, err
	}
	a, gone, err := s.sendCall(hc, method, u, header, body, token, key, timeout)
	if !cached || !callAddressStale(a, gone, err) {
		return u, envName, a, err
	}
	fresh, freshEnv, changed := res.refresh(base)
	if !changed {
		return u, envName, a, err
	}
	if u, err = callTarget(fresh, path); err != nil {
		return nil, "", callAnswer{}, err
	}
	a, _, err = s.sendCall(hc, method, u, header, body, token, key, timeout)
	return u, freshEnv, a, err
}

// printCallBody prints the answer for a person: JSON indented, anything else as it came.
func printCallBody(w io.Writer, a callAnswer) {
	if len(a.Body) == 0 {
		return
	}
	var out bytes.Buffer
	if isJSONType(a.ContentType) && json.Indent(&out, a.Body, "", "  ") == nil {
		fmt.Fprintln(w, out.String())
	} else {
		_, _ = w.Write(a.Body)
		if !bytes.HasSuffix(a.Body, []byte("\n")) {
			fmt.Fprintln(w)
		}
	}
	if a.Truncated {
		fmt.Fprintf(w, "(answer cut at %d MB)\n", callAnswerLimit>>20)
	}
}

// saveCallAnswer writes the answer's body to path (relative to the working directory), readable by
// this user alone since it is the business's data, and prints where it went. An answer past
// callAnswerLimit is saved cut and fails, so a partial file is never taken for the whole.
func (s *session) saveCallAnswer(path, org, app, envName, method, url string, a callAnswer) error {
	full := path
	if !filepath.IsAbs(full) {
		full = filepath.Join(s.env.Dir, full)
	}
	if err := os.WriteFile(full, a.Body, 0o600); err != nil {
		return output.New("CLI_ERROR", "The answer could not be saved: "+err.Error(), "Check the folder in --output exists and can be written.", map[string]any{"output": path})
	}
	if a.Truncated {
		return output.New("CLI_ERROR", fmt.Sprintf("The answer was over %d MB; %s holds only its first %d MB.", callAnswerLimit>>20, path, callAnswerLimit>>20),
			"Ask the app for less at a time, such as a page of the list.", map[string]any{"output": path, "bytes": len(a.Body)})
	}
	res := map[string]any{"org": org, "app": app, "environment": envName, "method": method, "url": url, "status": a.Status,
		"content_type": a.ContentType, "output": path, "bytes": len(a.Body)}
	if a.RequestID != "" {
		res["request_id"] = a.RequestID
	}
	s.printer.Result(res, func(w io.Writer) { fmt.Fprintf(w, "Saved %d bytes to %s.\n", len(a.Body), path) })
	if !s.printer.Quiet {
		fmt.Fprintf(s.env.Stderr, "%d %s from %s %s\n", a.Status, http.StatusText(a.Status), method, url)
	}
	return nil
}

// bodyIsData reads --body as --data.
func bodyIsData(_ *pflag.FlagSet, name string) pflag.NormalizedName {
	if name == "body" {
		name = "data"
	}
	return pflag.NormalizedName(name)
}

// callAnswered prints a 2xx answer, or saves its body to outFile when one is given.
func (s *session) callAnswered(outFile, org, app, envName, method, url string, a callAnswer) error {
	if outFile != "" {
		return s.saveCallAnswer(outFile, org, app, envName, method, url, a)
	}
	res := map[string]any{"org": org, "app": app, "environment": envName, "method": method, "url": url, "status": a.Status,
		"content_type": a.ContentType, "body": a.bodyValue(), "truncated": a.Truncated}
	if a.RequestID != "" {
		res["request_id"] = a.RequestID
	}
	s.printer.Result(res, func(w io.Writer) { printCallBody(w, a) })
	if !s.printer.Quiet {
		fmt.Fprintf(s.env.Stderr, "%d %s from %s %s\n", a.Status, http.StatusText(a.Status), method, url)
	}
	return nil
}
