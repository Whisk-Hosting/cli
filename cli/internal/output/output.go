package output

import (
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"

	"github.com/whisk-run/contract/errors"
)

const APIVersion = "v1"

const (
	ExitOK          = 0
	ExitError       = 1
	ExitNeedsHuman  = 2
	ExitValidation  = 3
	ExitAuth        = 4
	ExitUnavailable = 5
	ExitDeploy      = 6
)

type Error struct {
	Code    string
	Message string
	Fix     string
	Docs    string
	Details map[string]any
	Status  int
	Exit    int
}

func (e *Error) Error() string { return e.Message }

func New(code, message, fix string, details map[string]any) *Error {
	body := errors.New(code, message, fix, details)
	return &Error{Code: body.Error.Code, Message: body.Error.Message, Fix: body.Error.Fix, Docs: body.Error.Docs, Details: body.Error.Details}
}

func (e *Error) Body() map[string]any {
	details := e.Details
	if details == nil {
		details = map[string]any{}
	}
	docs := e.Docs
	if _, known := errors.Lookup(e.Code); docs == "" && known {
		docs = errors.DocsBase + e.Code
	}
	return map[string]any{"error": map[string]any{
		"code": e.Code, "message": e.Message, "fix": e.Fix, "docs": docs, "details": details,
	}}
}

var exitByCode = map[string]int{
	"NEEDS_HUMAN":                     ExitNeedsHuman,
	"GRANT_NEEDED":                    ExitNeedsHuman,
	"CONFIRMATION_NEEDED":             ExitNeedsHuman,
	"MANIFEST_INVALID":                ExitValidation,
	"MANIFEST_UNKNOWN_KEY":            ExitValidation,
	"CONVENTIONS_VERSION_UNSUPPORTED": ExitValidation,
	"DOCTOR_FAILED":                   ExitValidation,
	"SECRET_IN_COMMIT":                ExitValidation,
	"PLAN_LIMIT_PREVIEWS":             ExitValidation,
	"PRODUCTION_NEEDS_MAIN":           ExitValidation,
	"PUSH_BEHIND":                     ExitValidation,
	"MERGE_CONFLICT":                  ExitValidation,
	"AUTH_REQUIRED":                   ExitAuth,
	"TOKEN_EXPIRED":                   ExitAuth,
	"TOKEN_REVOKED":                   ExitAuth,
	"TOKEN_SCOPE":                     ExitAuth,
	"AGENT_CATEGORY":                  ExitAuth,
	"AGENT_PAUSED":                    ExitAuth,
	"TOKEN_INVALID":                   ExitAuth,
	"FORBIDDEN_ROLE":                  ExitAuth,
	"PLATFORM_UNAVAILABLE":            ExitUnavailable,
	"UPSTREAM_UNAVAILABLE":            ExitUnavailable,
	"NODE_DOWN":                       ExitUnavailable,
	"RESTORE_POINT_NOT_ARCHIVED":      ExitUnavailable,
	"BUILD_FAILED":                    ExitDeploy,
	"BUILD_TIMEOUT":                   ExitDeploy,
	"SECRET_IN_IMAGE":                 ExitDeploy,
	"FILE_CAPABILITY_IN_IMAGE":        ExitDeploy,
	"IMAGE_PULL_FAILED":               ExitDeploy,
	"HEALTH_CHECK_FAILED":             ExitDeploy,
	"CONTAINER_CRASHED":               ExitDeploy,
	"MIGRATE_FAILED":                  ExitDeploy,
	"PACKAGE_MALICIOUS":               ExitDeploy,
	"DEPLOY_CANCELLED":                ExitDeploy,
	"PLATFORM_DEPLOY_FAILED":          ExitUnavailable,
}

func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}
	var e *Error
	if !stderrors.As(err, &e) {
		return ExitError
	}
	if e.Exit != 0 {
		return e.Exit
	}
	if code, ok := exitByCode[e.Code]; ok {
		return code
	}
	return ExitError
}

type Printer struct {
	JSON     bool
	Quiet    bool
	Color    bool
	Out      io.Writer
	Err      io.Writer
	Version  string
	Update   *UpdateCheck
	Security *SecurityNotices
}

type SecurityNotices struct {
	mu   sync.Mutex
	seen []string
}

func (n *SecurityNotices) Add(v string) {
	if n == nil || v == "" {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, s := range n.seen {
		if s == v {
			return
		}
	}
	n.seen = append(n.seen, v)
}

func (n *SecurityNotices) All() []string {
	if n == nil {
		return nil
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.seen...)
}

type UpdateCheck struct {
	Current string

	mu     sync.Mutex
	latest string
}

func (u *UpdateCheck) SetLatest(v string) {
	u.mu.Lock()
	u.latest = v
	u.mu.Unlock()
}

func Outdated(current, latest string) bool {
	return latest != "" && current != "" && current != "dev" && current != latest
}

func (u *UpdateCheck) Notice() map[string]any {
	if u == nil {
		return nil
	}
	u.mu.Lock()
	latest := u.latest
	u.mu.Unlock()
	if !Outdated(u.Current, latest) {
		return nil
	}
	return map[string]any{"current": u.Current, "latest": latest, "fix": "Run whisk update, then retry anything that failed as an unknown command."}
}

func (u *UpdateCheck) Sentence() string {
	n := u.Notice()
	if n == nil {
		return ""
	}
	return fmt.Sprintf("whisk %s is available (this is %s). Run whisk update.", n["latest"], u.Current)
}

func (p Printer) Result(v map[string]any, human func(w io.Writer)) {
	if p.JSON {
		out := map[string]any{"whisk_cli": p.Version, "api": APIVersion}
		for k, val := range v {
			out[k] = val
		}
		if n := p.Update.Notice(); n != nil {
			out["cli_update"] = n
		}
		if n := p.Security.All(); n != nil {
			out["security_notice"] = n
		}
		enc := json.NewEncoder(p.Out)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(out)
		return
	}
	if human != nil {
		human(p.Out)
	}
}

func (p Printer) Line(v any, text string) {
	if p.JSON {
		enc := json.NewEncoder(p.Out)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(v)
		return
	}
	if text != "" {
		fmt.Fprintln(p.Out, text)
	}
}

func (p Printer) Block(w io.Writer, e *Error) {
	fmt.Fprintln(w, p.paint("31", e.Code)+": "+e.Message)
	if e.Fix != "" {
		fmt.Fprintln(w, "  "+e.Fix)
	}
	if url, ok := e.Details["url"].(string); ok && url != "" {
		fmt.Fprintln(w, "  "+url)
	}
}

func (p Printer) Progress(format string, args ...any) {
	if p.Quiet {
		return
	}
	fmt.Fprintf(p.Err, format+"\n", args...)
}

func (p Printer) Fail(err error) int {
	var e *Error
	if !stderrors.As(err, &e) {
		e = &Error{Code: "CLI_ERROR", Message: err.Error(), Fix: "Read the message; if it names a platform problem, retry with backoff."}
	}
	if p.JSON {
		body := e.Body()
		if n := p.Update.Notice(); n != nil {
			body["cli_update"] = n
		}
		if n := p.Security.All(); n != nil {
			body["security_notice"] = n
		}
		enc := json.NewEncoder(p.Out)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(body)
	} else {
		p.Block(p.Err, e)
	}
	return ExitCode(e)
}

func (p Printer) Table(w io.Writer, header []string, rows [][]string) {
	widths := make([]int, len(header))
	for i, h := range header {
		widths[i] = len(h)
	}
	for _, r := range rows {
		for i, c := range r {
			if i < len(widths) && len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	line := func(cells []string) string {
		parts := make([]string, len(cells))
		for i, c := range cells {
			if i == len(cells)-1 {
				parts[i] = c
			} else {
				parts[i] = c + strings.Repeat(" ", widths[i]-len(c))
			}
		}
		return strings.TrimRight(strings.Join(parts, "  "), " ")
	}
	fmt.Fprintln(w, p.paint("1", line(header)))
	for _, r := range rows {
		fmt.Fprintln(w, line(r))
	}
}

func (p Printer) paint(code, s string) string {
	if !p.Color {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (p Printer) Bold(s string) string { return p.paint("1", s) }
func (p Printer) Dim(s string) string  { return p.paint("2", s) }
func (p Printer) Warn(s string) string { return p.paint("33", s) }
func (p Printer) Bad(s string) string  { return p.paint("31", s) }
func (p Printer) Good(s string) string { return p.paint("32", s) }

func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func Seconds(ms int64) string {
	tenths := max((ms+50)/100, 1)
	return fmt.Sprintf("%d.%d s", tenths/10, tenths%10)
}
