package ownsignin

import (
	"path"
	"regexp"
	"strings"

	"github.com/whisk-run/contract/routes"
)

const (
	Rule = "W106"
	Code = "OWN_SIGNIN_NOT_PROMOTED"
)

func Keeps(public []string) bool { return routes.CoversAll(public) }

func Warn(public []string, asksPassword, promoted, shop bool) bool {
	return asksPassword && !promoted && !shop && Keeps(public)
}

var PasswordPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\btype\s*[=:]\s*\{?\s*["'` + "`" + `]?password\b`),
	regexp.MustCompile(`\.type\s*=\s*["'` + "`" + `]password["'` + "`" + `]`),
	regexp.MustCompile(`\b(?:PasswordField|PasswordInput)\b`),
}

func AsksPassword(content []byte) bool {
	for _, re := range PasswordPatterns {
		if re.Match(content) {
			return true
		}
	}
	return false
}

var pageExts = map[string]bool{
	".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true, ".cjs": true, ".mts": true, ".cts": true,
	".py": true, ".go": true,
	".html": true, ".htm": true, ".jinja": true, ".jinja2": true, ".j2": true, ".ejs": true,
	".hbs": true, ".handlebars": true, ".njk": true, ".svelte": true, ".vue": true, ".astro": true,
	".tmpl": true, ".gohtml": true, ".templ": true, ".erb": true, ".mustache": true,
}

func Page(p string) bool {
	if !pageExts[strings.ToLower(path.Ext(p))] {
		return false
	}
	base := path.Base(p)
	if strings.HasSuffix(base, "_test.go") || strings.HasPrefix(base, "test_") ||
		strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") {
		return false
	}
	for _, seg := range strings.Split(path.Dir(p), "/") {
		switch seg {
		case "test", "tests", "__tests__", "spec", "fuzz",
			"node_modules", ".venv", "venv", "vendor", "dist", "build", ".next", "__pycache__", ".whisk", ".git", "site-packages":
			return false
		}
	}
	return true
}

func Shop(commerce string) bool { return commerce == "medusa" }

func Message(app string) string {
	return "Every route of " + app + " is public (routes.public covers /**) and it asks for a password, so it runs its own sign-in, which only a Promoted app may do; it still deploys."
}

func Fix(app, promote string) string {
	return "If " + app + " must keep its own sign-in, ask an owner or billing contact to make it a Promoted app at " + promote + " (it is charged, so it is their choice). Otherwise remove the password field and list under routes.public only the routes that must be public, and the platform signs people in."
}
