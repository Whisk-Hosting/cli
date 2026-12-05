package observe

import (
	"path"
	"strings"
)

const ErrorsPattern = `SENTRY_DSN|(Sentry|sentry_sdk|sentry)\.(init|Init)\(`

const TracesPattern = `OTEL_EXPORTER_OTLP_(TRACES_)?ENDPOINT|NodeSDK|TracerProvider|registerOTel|opentelemetry-instrument|@opentelemetry/auto-instrumentations-node/register`

var codeExts = []string{".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".mts", ".cts", ".py", ".go"}

var startFiles = []string{"Dockerfile", "Procfile", "package.json"}

var skipDirs = []string{"node_modules", ".venv", "venv", "vendor", "dist", "build", ".next", "__pycache__", ".whisk", ".git", "site-packages", "test", "tests", "__tests__", "spec", "fuzz"}

func Read(p string) bool {
	for _, seg := range strings.Split(path.Dir(p), "/") {
		for _, d := range skipDirs {
			if seg == d {
				return false
			}
		}
	}
	base := path.Base(p)
	for _, f := range startFiles {
		if base == f {
			return true
		}
	}
	if strings.HasSuffix(base, ".Dockerfile") {
		return true
	}
	if strings.HasSuffix(base, "_test.go") || strings.HasPrefix(base, "test_") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") {
		return false
	}
	ext := strings.ToLower(path.Ext(base))
	for _, e := range codeExts {
		if ext == e {
			return true
		}
	}
	return false
}

func Pathspecs() []string {
	out := []string{}
	for _, e := range codeExts {
		out = append(out, "*"+e)
	}
	for _, f := range startFiles {
		out = append(out, f, "*/"+f)
	}
	out = append(out, "*.Dockerfile")
	for _, d := range skipDirs {
		out = append(out, ":(exclude,glob)**/"+d+"/**")
	}
	return append(out, ":(exclude)*_test.go", ":(exclude)*.test.*", ":(exclude)*.spec.*", ":(exclude,glob)**/test_*")
}
