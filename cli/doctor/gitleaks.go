package doctor

import (
	"fmt"
	"strings"
	"sync"

	"github.com/spf13/viper"
	"github.com/zricethezav/gitleaks/v8/config"
	"github.com/zricethezav/gitleaks/v8/detect"
)

// W010 runs the same rule set as the pre-receive hook: gitleaks' default configuration,
// extended by the repository's own .gitleaks.toml when it has one. Values are never returned,
// only the rule, file and line.

type secretHit struct {
	Rule string
	File string
	Line int
}

// configs holds each .gitleaks.toml read, by its text: building gitleaks' rules compiles some
// hundreds of patterns, a fifth of a second, and a process that checks many repositories (the
// doctor's tests, the templates' checks) reads the same few. The rules are only read once made.
var configs sync.Map // string -> config.Config

func newDetector(r Repo) (*detect.Detector, error) {
	src := r.Read(".gitleaks.toml")
	if src == nil {
		src = []byte(config.DefaultConfig)
	}
	cfg, err := gitleaksConfig(string(src))
	if err != nil {
		return nil, err
	}
	d := detect.NewDetector(cfg)
	if r.Has(".gitleaksignore") {
		_ = d.AddGitleaksIgnore(r.Dir + "/.gitleaksignore")
	}
	return d, nil
}

// gitleaksConfig is the rules a .gitleaks.toml's text makes, made once for each text.
func gitleaksConfig(src string) (config.Config, error) {
	if c, ok := configs.Load(src); ok {
		return c.(config.Config), nil
	}
	v := viper.New()
	v.SetConfigType("toml")
	if err := v.ReadConfig(strings.NewReader(src)); err != nil {
		return config.Config{}, fmt.Errorf(".gitleaks.toml: %v", err)
	}
	var vc config.ViperConfig
	if err := v.Unmarshal(&vc); err != nil {
		return config.Config{}, fmt.Errorf(".gitleaks.toml: %v", err)
	}
	cfg, err := vc.Translate()
	if err != nil {
		return config.Config{}, fmt.Errorf(".gitleaks.toml: %v", err)
	}
	configs.Store(src, cfg)
	return cfg, nil
}

func secretFindings(r Repo) ([]secretHit, error) {
	d, err := newDetector(r)
	if err != nil {
		return nil, err
	}
	var out []secretHit
	for _, f := range r.Files {
		if !f.Tracked || f.Content == nil || f.Path == ".gitleaks.toml" {
			continue
		}
		for _, finding := range d.Detect(detect.Fragment{Raw: string(f.Content), FilePath: f.Path}) { //nolint:staticcheck // gitleaks v8 has no replacement for Fragment yet; v9 brings sources.Fragment
			out = append(out, secretHit{Rule: finding.RuleID, File: f.Path, Line: finding.StartLine + 1})
		}
	}
	return out, nil
}

// envExampleClean reports whether a .env.example holds only names (NAME=) and comments.
func envExampleClean(content []byte) bool {
	for _, line := range strings.Split(string(content), "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		_, value, ok := strings.Cut(t, "=")
		if !ok || strings.TrimSpace(value) != "" {
			return false
		}
	}
	return true
}
