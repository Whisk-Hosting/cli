package api

import (
	"context"

	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
)

type TraceSummary = apitypes.TraceSummary

type TraceUsage = apitypes.TraceUsage

type TraceList = apitypes.TraceList

type SpanEvent = apitypes.TraceEvent

type Span = apitypes.TraceSpan

type Trace = apitypes.TraceDetail

type TraceQuery struct {
	Env   string
	Since string
	Until string
	Q     string
	MinMS int64
	Sort  string
	Limit int
}

func (c *Client) Traces(ctx context.Context, org, app string, q TraceQuery) (TraceList, error) {
	return Send(ctx, c, endpoints.ListTraces, endpoints.ListTracesQuery{Env: q.Env, Since: q.Since, Until: q.Until, Q: q.Q,
		MinMS: int(max(q.MinMS, 0)), Sort: q.Sort, Limit: max(q.Limit, 0)}, org, app)
}
