package keyshapes

import "regexp"

type Shape struct {
	Name    string
	Pattern string
}

var Shapes = []Shape{
	{"stripe_key", `\b[rs]k_live_[0-9A-Za-z]{16,}`},
	{"stripe_webhook_secret", `\bwhsec_[0-9A-Za-z+/=]{24,}`},
	{"github_token", `\b(?:gh[pousr]_[0-9A-Za-z]{36,}|github_pat_[0-9A-Za-z_]{40,})`},
	{"aws_access_key", `\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`},
	{"slack_token", `\bxox[abposr]-[0-9A-Za-z-]{10,}`},
	{"anthropic_key", `\bsk-ant-[0-9A-Za-z_-]{20,}`},
	{"openai_key", `\bsk-(?:proj-|svcacct-|admin-)?[0-9A-Za-z_-]{32,}`},
	{"google_api_key", `\bAIza[0-9A-Za-z_-]{35}`},
	{"sendgrid_key", `\bSG\.[0-9A-Za-z_-]{16,}\.[0-9A-Za-z_-]{16,}`},
}

func Mask(name string) string { return "[REDACTED:" + name + "]" }

var compiled = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(Shapes))
	for i, s := range Shapes {
		out[i] = regexp.MustCompile(s.Pattern)
	}
	return out
}()

func Text(v string) string {
	return maskFrom(v, 0)
}

func maskFrom(v string, i int) string {
	if i >= len(compiled) {
		return v
	}
	return maskFrom(compiled[i].ReplaceAllLiteralString(v, Mask(Shapes[i].Name)), i+1)
}

func Is(name, v string) bool {
	for i, s := range Shapes {
		if s.Name == name {
			return compiled[i].MatchString(v)
		}
	}
	return false
}
