package whisk

import (
	"time"

	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"

	"github.com/whisk-run/cli/internal/api"
)

func (s *session) followed(client *api.Client, org, app, deployID string, result map[string]any) []string {
	if !s.followsData && s.forkUpdate == nil {
		return nil
	}
	d, err := api.Call(s.ctx, client, endpoints.GetDeploy, org, app, deployID)
	if err != nil {
		return nil
	}
	var lines []string
	if d.Data != nil {
		result["data"] = d.Data
		lines = append(lines, dataLines(d.Data)...)
	}
	if d.Hold != nil {
		result["hold"] = d.Hold
		lines = append(lines, holdLines(d.Hold)...)
	}
	return lines
}

func unsettled(d api.Deploy) bool {
	return (d.Data != nil && d.Data.EndedAt == nil) || (d.Hold != nil && d.Hold.EndedAt == nil)
}

func holdLines(h *apitypes.UpdateHold) []string {
	if h == nil {
		return nil
	}
	switch h.State {
	case apitypes.UpdateHoldHeld:
		return []string{"switch: the app's requests wait while the update switches"}
	case apitypes.UpdateHoldSwitched:
		return []string{"switch: the app's requests waited " + waited(h) + " while the update switched, so nothing was written in between"}
	case apitypes.UpdateHoldPutBack:
		point := ""
		if h.PointAt != nil {
			point = " at " + when(h.PointAt)
		}
		return []string{"switch: the update did not go live, so its data was put back as it was" + point + ", and the version that was live answers again"}
	case apitypes.UpdateHoldUnchanged:
		return []string{"switch: the update did not go live and changed no data, and the version that was live answers again"}
	case apitypes.UpdateHoldReleased:
		return []string{"switch: the update went on while the version that was live served"}
	}
	return []string{"switch: " + string(h.State)}
}

func waited(h *apitypes.UpdateHold) string {
	if h.EndedAt == nil {
		return "until it ends"
	}
	return spanWords(max(h.EndedAt.Sub(h.StartedAt), time.Second))
}
