package gitcmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	werrors "github.com/whisk-run/contract/errors"
	"github.com/whisk-run/contract/run"
)

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

func (r Result) OK() bool { return r.ExitCode == 0 }

func (r Result) Out() string { return strings.TrimSpace(r.Stdout) }

type Runner interface {
	Run(ctx context.Context, dir string, env []string, args ...string) (Result, error)
}

var ErrNotInstalled = errors.New("git is not installed or not on PATH")

const Timeout = 30 * time.Minute

type Exec struct{}

func (Exec) Run(ctx context.Context, dir string, env []string, args ...string) (Result, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return Result{}, ErrNotInstalled
	}
	cmd := run.Command(ctx, Timeout, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	res := Result{Stdout: out.String(), Stderr: errb.String()}
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		res.ExitCode = exit.ExitCode()
		if res.ExitCode == 0 {
			res.ExitCode = 1
		}
	default:
		return res, err
	}
	return res, nil
}

const TokenVar = "WHISK_GIT_TOKEN"

func Credential(token, gitURL string) (env []string, args []string, err error) {
	origin, err := CredentialOrigin(gitURL)
	if err != nil {
		return nil, nil, err
	}
	env = []string{TokenVar + "=" + token, "GIT_TERMINAL_PROMPT=0"}
	args = []string{
		"-c", "credential.helper=",
		"-c", "credential." + origin + `.helper=!f() { echo username=whisk; echo "password=$` + TokenVar + `"; }; f`,
	}
	return env, args, nil
}

func CredentialOrigin(gitURL string) (string, error) {
	u, err := url.Parse(gitURL)
	if err != nil || !reHost.MatchString(u.Host) || u.User != nil {
		return "", fmt.Errorf("the platform gave a git address that is not a plain https URL: %q", gitURL)
	}
	switch {
	case u.Scheme == "https":
	case u.Scheme == "http" && loopback(u.Hostname()):
	default:
		return "", fmt.Errorf("refusing to send the token to %s: the platform's git address must use https", u.Scheme+"://"+u.Host)
	}
	return u.Scheme + "://" + u.Host, nil
}

func HelperKey(origin string) string { return "credential." + origin + ".helper" }

func HelperValues(exe string) []string {
	return []string{"", `!"` + filepath.ToSlash(exe) + `" git-credential`}
}

func HelperPlan(key string, current, want []string) [][]string {
	if slices.Equal(current, want) {
		return nil
	}
	return slices.Concat(unsetAll(key, current), slices.Collect(func(yield func([]string) bool) {
		for _, v := range want {
			if !yield([]string{"--add", key, v}) {
				return
			}
		}
	}))
}

func unsetAll(key string, current []string) [][]string {
	if len(current) == 0 {
		return nil
	}
	return [][]string{{"--unset-all", key}}
}

func ConfigValues(stdout string) []string {
	trimmed := strings.TrimSuffix(strings.ReplaceAll(stdout, "\r\n", "\n"), "\n")
	if stdout == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

var reHost = regexp.MustCompile(`^(([A-Za-z0-9-]+\.)*[A-Za-z0-9-]+|\[[0-9A-Fa-f:.]+\])(:[0-9]+)?$`)

func loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

var SchannelArgs = []string{"-c", "http.sslBackend=schannel"}

var StallArgs = []string{"-c", "http.version=HTTP/1.1", "-c", "http.lowSpeedLimit=1000", "-c", "http.lowSpeedTime=60"}

func Networked(credential []string, command ...string) []string {
	return slices.Concat(credential, StallArgs, command)
}

type Sideband struct {
	DeployID string
	Error    *werrors.Detail
	Lines    []string
}

var (
	reAnsi   = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
	reCoded  = regexp.MustCompile(`^([A-Z][A-Z0-9_]+): (.*)$`)
	reDeploy = regexp.MustCompile(`^deploy ([A-Za-z0-9_-]+)$`)
)

func stripAnsi(s string) string {
	for {
		next := reAnsi.ReplaceAllString(s, "")
		if next == s {
			return s
		}
		s = next
	}
}

func ParseSideband(stderr string) Sideband {
	var sb Sideband
	for _, raw := range strings.FieldsFunc(stderr, func(r rune) bool { return r == '\n' || r == '\r' }) {
		line := strings.TrimSpace(stripAnsi(raw))
		line = strings.TrimPrefix(line, "remote: ")
		line = strings.TrimSpace(line)
		payload, ok := strings.CutPrefix(line, "whisk:")
		if !ok {
			continue
		}
		payload = strings.TrimSpace(payload)
		if payload == "" {
			continue
		}
		sb.Lines = append(sb.Lines, payload)
		switch {
		case strings.HasPrefix(payload, "{"):
			var body werrors.Body
			if err := json.Unmarshal([]byte(payload), &body); err == nil && body.Error.Code != "" {
				d := body.Error
				sb.Error = &d
			}
		case reDeploy.MatchString(payload):
			sb.DeployID = reDeploy.FindStringSubmatch(payload)[1]
		case strings.HasPrefix(payload, "fix: "):
			if sb.Error != nil && sb.Error.Fix == "" {
				sb.Error.Fix = strings.TrimPrefix(payload, "fix: ")
			}
		case strings.HasPrefix(payload, "docs: "):
			if sb.Error != nil && sb.Error.Docs == "" {
				sb.Error.Docs = strings.TrimPrefix(payload, "docs: ")
			}
		case reCoded.MatchString(payload):
			m := reCoded.FindStringSubmatch(payload)
			if sb.Error == nil {
				sb.Error = &werrors.Detail{Code: m[1], Message: m[2], Docs: werrors.DocsBase + m[1]}
			}
		}
	}
	return sb
}

type PushOutcome int

const (
	PushUnknown PushOutcome = iota
	PushUpdated
	PushUpToDate
	PushRejected
)

func ParsePush(stdout string) (outcome PushOutcome, summary string) {
	for _, line := range strings.Split(stdout, "\n") {
		parts := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(parts) < 2 || len(parts[0]) != 1 {
			continue
		}
		summary = ""
		if len(parts) >= 3 {
			summary = strings.TrimSpace(parts[2])
		}
		switch parts[0] {
		case "=":
			return PushUpToDate, summary
		case "!":
			return PushRejected, summary
		case " ", "+", "*", "-":
			return PushUpdated, summary
		}
	}
	if strings.Contains(stdout, "Everything up-to-date") {
		return PushUpToDate, "up to date"
	}
	return PushUnknown, ""
}

func Behind(summary string) bool {
	return strings.HasPrefix(summary, "[rejected]") &&
		(strings.Contains(summary, "fetch first") || strings.Contains(summary, "non-fast-forward"))
}

func ParseStatus(stdout string) []string {
	return slices.Collect(func(yield func(string) bool) {
		for _, raw := range strings.Split(stdout, "\n") {
			line := strings.TrimRight(raw, "\r")
			if len(line) >= 4 && !yield(strings.TrimSpace(line[3:])) {
				return
			}
		}
	})
}

func Failure(stderr string, outcome PushOutcome) (kind string) {
	low := strings.ToLower(stderr)
	switch {
	case strings.Contains(low, "ssl certificate problem"), strings.Contains(low, "unable to get local issuer certificate"),
		strings.Contains(low, "server certificate verification failed"), strings.Contains(low, "certificate verify failed"):
		return "tls"
	case strings.Contains(low, "could not resolve host"), strings.Contains(low, "failed to connect"),
		strings.Contains(low, "connection refused"), strings.Contains(low, "connection reset"),
		strings.Contains(low, "timed out"), strings.Contains(low, "unable to access"):
		return "network"
	case strings.Contains(low, "authentication failed"), strings.Contains(low, "403"),
		strings.Contains(low, "401"), strings.Contains(low, "invalid username or password"),
		strings.Contains(low, "could not read username"):
		return "auth"
	case outcome == PushRejected, strings.Contains(low, "[remote rejected]"), strings.Contains(low, "[rejected]"):
		return "rejected"
	case strings.Contains(low, "the remote end hung up"), strings.Contains(low, "unexpected disconnect"),
		strings.Contains(low, "early eof"), strings.Contains(low, "empty reply from server"),
		strings.Contains(low, "operation too slow"):
		return "network"
	}
	return "other"
}

func LastLines(text string, n int) []string {
	kept := slices.Collect(func(yield func(string) bool) {
		for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
			if strings.TrimSpace(l) != "" && !yield(strings.TrimRight(l, "\r")) {
				return
			}
		}
	})
	return kept[max(0, len(kept)-n):]
}

func TraceEnv(path string) []string {
	return []string{"GIT_TRACE_CURL=" + path, "GIT_TRACE_CURL_NO_DATA=1", "GIT_TRACE_REDACT=1"}
}

var reRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func RequestID(trace string) string {
	ids := slices.Collect(func(yield func(string) bool) {
		for _, line := range strings.Split(trace, "\n") {
			_, header, received := strings.Cut(line, "<= Recv header:")
			name, raw, named := strings.Cut(header, ":")
			value := strings.TrimSpace(raw)
			if received && named && strings.EqualFold(strings.TrimSpace(name), "X-Whisk-Request-Id") && reRequestID.MatchString(value) && !yield(value) {
				return
			}
		}
	})
	if len(ids) == 0 {
		return ""
	}
	return ids[len(ids)-1]
}
