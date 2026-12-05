package whisk

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/whisk-run/cli/internal/output"
)

const maxDeleteApps = 50

type appRef struct{ org, app string }

type deleteTarget struct{ org, id, slug, name string }

func parseAppRefs(args []string, org func() (string, error)) ([]appRef, error) {
	out := make([]appRef, 0, len(args))
	var current string
	for _, a := range args {
		o, app, scoped := strings.Cut(strings.TrimSpace(a), "/")
		if !scoped {
			o, app = "", o
		}
		if app == "" || (scoped && o == "") || strings.Contains(app, "/") {
			return nil, output.New("INVALID_REQUEST", fmt.Sprintf("%q is not an app.", a), "Name each app as <app> or <org>/<app>.", map[string]any{"app": a})
		}
		if !scoped {
			if current == "" {
				got, err := org()
				if err != nil {
					return nil, err
				}
				current = got
			}
			o = current
		}
		out = append(out, appRef{org: o, app: app})
	}
	return out, nil
}

func uniqueTargets(ts []deleteTarget) []deleteTarget {
	seen := map[string]bool{}
	out := make([]deleteTarget, 0, len(ts))
	for _, t := range ts {
		if seen[t.id] {
			continue
		}
		seen[t.id] = true
		out = append(out, t)
	}
	return out
}

func deleteURL(dash string, ts []deleteTarget) string {
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = url.QueryEscape(t.org) + ":" + url.QueryEscape(t.id)
	}
	return dash + "/delete-apps?apps=" + strings.Join(parts, ",")
}

func needsHumanDelete(dash string, ts []deleteTarget) *output.Error {
	link := deleteURL(dash, ts)
	names := make([]string, len(ts))
	apps := make([]map[string]any, len(ts))
	for i, t := range ts {
		names[i] = t.org + "/" + t.slug
		apps[i] = map[string]any{"org": t.org, "app": t.slug, "id": t.id, "name": t.name}
	}
	what := "1 app"
	if len(ts) != 1 {
		what = fmt.Sprintf("%d apps", len(ts))
	}
	return &output.Error{
		Code:    "NEEDS_HUMAN",
		Message: fmt.Sprintf("Deleting %s (%s) needs a person to confirm. Deleted apps stop at once and can be restored for 7 days.", what, strings.Join(names, ", ")),
		Fix:     "Ask an owner or admin to open " + link + " and confirm. whisk apps deleted lists them afterwards, and whisk apps restore <id> brings one back.",
		Docs:    "https://skill.whisk.run/errors/NEEDS_HUMAN",
		Details: map[string]any{"url": link, "reason": "delete_apps", "apps": apps},
	}
}
