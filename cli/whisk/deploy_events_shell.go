//purity:shell

package whisk

import "github.com/whisk-run/cli/internal/api"

func printEvent(s *session, ev api.DeployEvent) {
	if s.json {
		s.printer.Line(ev, "")
		return
	}
	line, shown := phaseLine(ev.Phase, ev.Phase.At.Local())
	if !shown {
		return
	}
	s.printer.Progress("%s", line)
}
