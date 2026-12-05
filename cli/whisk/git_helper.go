package whisk

import (
	"net/url"
	"strings"

	"github.com/whisk-run/cli/internal/gitcmd"
)

func (s *session) setupGitHelper(gitURL string) {
	if !s.env.SetupGit || gitURL == "" {
		return
	}
	origin, err := gitcmd.CredentialOrigin(gitURL)
	if err != nil || !strings.HasPrefix(origin, "https://") {
		return
	}
	exe, err := s.executable()
	if err != nil {
		return
	}
	key := gitcmd.HelperKey(origin)
	cur, err := s.git.Run(s.ctx, s.env.Dir, nil, "config", "--global", "--get-all", key)
	if err != nil || (!cur.OK() && cur.ExitCode != 1) {
		return
	}
	var current []string
	if cur.OK() {
		current = gitcmd.ConfigValues(cur.Stdout)
	}
	plan := gitcmd.HelperPlan(key, current, gitcmd.HelperValues(exe))
	for _, args := range plan {
		res, err := s.git.Run(s.ctx, s.env.Dir, nil, append([]string{"config", "--global"}, args...)...)
		if err != nil || !res.OK() {
			s.printer.Progress("Could not make whisk git's sign-in for %s in your global git config (%s), so plain git commands there may ask for a password; whisk deploy is not affected. Run: git config --global --add %s %q",
				origin, lastLine(gitcmd.LastLines(res.Stderr, 1)), key, gitcmd.HelperValues(exe)[1])
			return
		}
	}
	if len(plan) > 0 {
		s.printer.Progress("git now signs in to %s with your Whisk login, so git push and pull there never ask for a password.", origin)
	}
}

func gitURLOf(api string) string {
	u, err := url.Parse(api)
	if err != nil || u.Scheme != "https" || u.Port() != "" {
		return ""
	}
	rest, ok := strings.CutPrefix(u.Hostname(), "api.")
	if !ok || rest == "" {
		return ""
	}
	return "https://git." + rest
}
