package whisk

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/whisk-run/cli/internal/api"
	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract/status"
)

const deployStallLimit = 25 * time.Minute

func phaseSince(d api.Deploy) time.Time {
	if n := len(d.Phases); n > 0 && !d.Phases[n-1].At.IsZero() {
		return d.Phases[n-1].At
	}
	return d.CreatedAt
}

func stalled(d api.Deploy, now time.Time) (time.Duration, bool) {
	if d.Status != status.DeployQueued && d.Status != status.DeployBuilding {
		return 0, false
	}
	since := phaseSince(d)
	if since.IsZero() {
		return 0, false
	}
	waited := now.Sub(since)
	return waited, waited >= deployStallLimit
}

func stuckDeploy(deploys []api.Deploy, environment string, now time.Time) (api.Deploy, time.Duration, bool) {
	var found api.Deploy
	var longest time.Duration
	ok := false
	for _, d := range deploys {
		if environment != "" && d.Environment != environment {
			continue
		}
		if waited, is := stalled(d, now); is && waited > longest {
			found, longest, ok = d, waited, true
		}
	}
	return found, longest, ok
}

func spanWords(d time.Duration) string {
	unit := func(n int, one string) string {
		if n == 1 {
			return "1 " + one
		}
		return fmt.Sprintf("%d %ss", n, one)
	}
	switch {
	case d < time.Minute:
		return unit(int(d.Seconds()), "second")
	case d < 2*time.Hour:
		return unit(int(d.Minutes()), "minute")
	case d < 48*time.Hour:
		return unit(int(d.Hours()), "hour")
	}
	return unit(int(d.Hours()/24), "day")
}

func deployInProgress(d api.Deploy, waited time.Duration, lead string, extra map[string]any) *output.Error {
	details := map[string]any{"deploy_id": d.ID, "status": d.Status, "environment": d.Environment, "since": phaseSince(d).UTC().Format(time.RFC3339), "waited_seconds": int(waited.Seconds())}
	if d.CommitSHA != "" {
		details["commit_sha"] = d.CommitSHA
	}
	for k, v := range extra {
		details[k] = v
	}
	what := fmt.Sprintf("deploy %s has been %s for %s without finishing", d.ID, d.Status, spanWords(waited))
	var msg string
	if lead != "" {
		msg = lead + ", and " + what + "."
	} else {
		msg = "D" + what[1:] + "."
	}
	fix := fmt.Sprintf("Wait for it with whisk deploys info %s, or cancel it with whisk deploys cancel %s and run whisk deploy again.", d.ID, d.ID)
	return output.New("DEPLOY_IN_PROGRESS", msg, fix, details)
}

func (s *session) pushFailed(client *api.Client, org, app, environment string, err error) error {
	var e *output.Error
	if !errors.As(err, &e) || e.Code != "PLATFORM_UNAVAILABLE" || e.Details["git"] == nil {
		return err
	}
	ctx, cancel := context.WithTimeout(s.ctx, 15*time.Second)
	defer cancel()
	deploys, lerr := client.ListDeploys(ctx, org, app, 20)
	if lerr != nil {
		return err
	}
	d, waited, ok := stuckDeploy(deploys, environment, s.now())
	if !ok {
		return err
	}
	return deployInProgress(d, waited, "git push lost its connection to the platform", map[string]any{"git": e.Details["git"], "summary": e.Details["summary"]})
}
