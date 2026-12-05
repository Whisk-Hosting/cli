package doctor

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/whisk-run/cli/internal/stack"
)

type tracker struct {
	Name  string
	Signs []string
	Needs []cspNeed
}

type cspNeed struct {
	Directive, Scheme, Host, Source string
}

var trackers = []tracker{
	{"Google Analytics", []string{"googletagmanager.com", "google-analytics.com", "@next/third-parties/google", "react-ga4"}, []cspNeed{
		{"script-src", "", "www.googletagmanager.com", "https://www.googletagmanager.com"},
		{"connect-src", "", "www.google-analytics.com", "https://*.google-analytics.com"},
		{"connect-src", "", "region1.google-analytics.com", "https://*.google-analytics.com"},
		{"connect-src", "", "region1.analytics.google.com", "https://*.analytics.google.com"},
		{"connect-src", "", "www.googletagmanager.com", "https://www.googletagmanager.com"},
		{"img-src", "", "www.google-analytics.com", "https://*.google-analytics.com"},
		{"img-src", "", "www.googletagmanager.com", "https://www.googletagmanager.com"},
	}},
	{"PostHog", []string{"posthog.com"}, []cspNeed{
		{"script-src", "", "us-assets.i.posthog.com", "https://*.posthog.com"},
		{"connect-src", "", "us.i.posthog.com", "https://*.posthog.com"},
	}},
	{"Plausible", []string{"plausible.io"}, []cspNeed{
		{"script-src", "", "plausible.io", "https://plausible.io"},
		{"connect-src", "", "plausible.io", "https://plausible.io"},
	}},
	{"Fathom", []string{"usefathom.com", "fathom-client"}, []cspNeed{
		{"script-src", "", "cdn.usefathom.com", "https://cdn.usefathom.com"},
		{"connect-src", "", "cdn.usefathom.com", "https://cdn.usefathom.com"},
	}},
	{"Microsoft Clarity", []string{"clarity.ms"}, []cspNeed{
		{"script-src", "", "www.clarity.ms", "https://*.clarity.ms"},
		{"connect-src", "", "a.clarity.ms", "https://*.clarity.ms"},
		{"img-src", "", "c.clarity.ms", "https://*.clarity.ms"},
	}},
	{"Hotjar", []string{"hotjar.com", "@hotjar/browser"}, []cspNeed{
		{"script-src", "", "static.hotjar.com", "https://*.hotjar.com"},
		{"connect-src", "", "in.hotjar.com", "https://*.hotjar.com"},
		{"connect-src", "", "content.hotjar.io", "https://*.hotjar.io"},
		{"connect-src", "wss", "ws.hotjar.com", "wss://*.hotjar.com"},
	}},
}

var cspFallback = map[string][]string{
	"script-src":  {"script-src-elem", "script-src", "default-src"},
	"connect-src": {"connect-src", "default-src"},
	"img-src":     {"img-src", "default-src"},
}

type policy map[string][]string

func parsePolicy(text string) policy {
	p := policy{}
	for _, part := range strings.Split(text, ";") {
		f := strings.Fields(part)
		if len(f) == 0 {
			continue
		}
		name := strings.ToLower(f[0])
		if _, seen := p[name]; !seen {
			p[name] = f[1:]
		}
	}
	return p
}

func (p policy) allows(d, scheme, host string) bool {
	for _, name := range cspFallback[d] {
		if sources, ok := p[name]; ok {
			for _, s := range sources {
				if sourceAllows(s, scheme, host) {
					return true
				}
			}
			return false
		}
	}
	return true
}

func sourceAllows(src, scheme, host string) bool {
	s := strings.ToLower(strings.TrimSpace(src))
	schemeOK := func(want string) bool {
		switch want {
		case scheme:
			return true
		case "http":
			return scheme == "https"
		case "https":
			return scheme == "wss"
		case "ws":
			return scheme == "wss"
		}
		return false
	}
	switch {
	case s == "" || strings.HasPrefix(s, "'"):
		return false
	case s == "*":
		return scheme == "https" || scheme == "http" || scheme == "wss" || scheme == "ws"
	case strings.HasSuffix(s, ":") && !strings.Contains(s, "/"):
		return schemeOK(strings.TrimSuffix(s, ":"))
	}
	if i := strings.Index(s, "://"); i >= 0 {
		if !schemeOK(s[:i]) {
			return false
		}
		s = s[i+3:]
	} else if scheme != "https" && scheme != "wss" {
		return false
	}
	if i := strings.IndexAny(s, "/"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndex(s, ":"); i >= 0 {
		s = s[:i]
	}
	if rest, ok := strings.CutPrefix(s, "*."); ok {
		return strings.HasSuffix(host, "."+rest)
	}
	return s == host
}

var cspText = regexp.MustCompile("[\"'`]([^\"'`]*(?:default-src|script-src|connect-src|img-src)[^\"'`]*)[\"'`]")

func policyIn(content []byte) (string, int) {
	if !bytes.Contains(bytes.ToLower(content), []byte("content-security-policy")) {
		return "", 0
	}
	lower := bytes.ToLower(content)
	if bytes.Count(lower, []byte("content-security-policy-report-only")) == bytes.Count(lower, []byte("content-security-policy")) {
		return "", 0
	}
	var parts []string
	first := 0
	for i, line := range bytes.Split(content, []byte("\n")) {
		for _, m := range cspText.FindAllSubmatch(line, -1) {
			parts = append(parts, string(m[1]))
			if first == 0 {
				first = i + 1
			}
		}
	}
	return strings.Join(parts, ";"), first
}

var cspFiles = map[string]bool{
	".html": true, ".htm": true, ".js": true, ".jsx": true, ".ts": true, ".tsx": true, ".mjs": true,
	".cjs": true, ".astro": true, ".vue": true, ".svelte": true, ".py": true, ".go": true, ".json": true,
}

func blocked(p policy, used []tracker) []string {
	var out []string
	for _, t := range used {
		add := map[string][]string{}
		var order []string
		for _, n := range t.Needs {
			scheme := n.Scheme
			if scheme == "" {
				scheme = "https"
			}
			if p.allows(n.Directive, scheme, n.Host) {
				continue
			}
			if _, ok := add[n.Directive]; !ok {
				order = append(order, n.Directive)
			}
			if !slices.Contains(add[n.Directive], n.Source) {
				add[n.Directive] = append(add[n.Directive], n.Source)
			}
		}
		if len(order) == 0 {
			continue
		}
		var parts []string
		for _, d := range order {
			parts = append(parts, strings.Join(add[d], " ")+" to "+d)
		}
		out = append(out, t.Name+" needs "+strings.Join(parts, ", "))
	}
	return out
}

func trackersIn(files []File) []tracker {
	var used []tracker
	for _, t := range trackers {
		for _, f := range files {
			if f.Content == nil || !cspFiles[strings.ToLower(path.Ext(f.Path))] || stack.IsVendored(f.Path) || stack.IsTest(f.Path) {
				continue
			}
			if containsAny(f.Content, t.Signs) {
				used = append(used, t)
				break
			}
		}
	}
	return used
}

func containsAny(b []byte, signs []string) bool {
	for _, s := range signs {
		if bytes.Contains(b, []byte(s)) {
			return true
		}
	}
	return false
}

func w178(r Repo, _ Context) outcome {
	used := trackersIn(r.Files)
	if len(used) == 0 {
		return outcome{}
	}
	var out outcome
	report := func(file string, line int, text string) {
		if lacks := blocked(parsePolicy(text), used); len(lacks) > 0 {
			out = out.add("W178", file, line, fmt.Sprintf("The Content-Security-Policy in %s blocks the app's analytics, which then records no visits: %s.", file, strings.Join(lacks, "; ")))
		}
	}
	if r.HasManifest {
		keys := make([]string, 0, len(r.Manifest.Routes.Headers))
		for k := range r.Manifest.Routes.Headers {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if strings.EqualFold(k, "Content-Security-Policy") {
				report(manifestFile, yamlLine(r.ManifestNode, "/routes/headers"), r.Manifest.Routes.Headers[k])
			}
		}
	}
	for _, f := range r.Files {
		if f.Content == nil || !cspFiles[strings.ToLower(path.Ext(f.Path))] || stack.IsVendored(f.Path) || stack.IsTest(f.Path) {
			continue
		}
		if text, line := policyIn(f.Content); text != "" {
			report(f.Path, line, text)
		}
	}
	return out
}
