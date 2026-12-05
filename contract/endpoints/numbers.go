package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	PostVisit  = New[apitypes.VisitBeacon, apitypes.VisitReceipt]("POST /v1/visits")
	PostReplay = New[apitypes.ReplayChunk, apitypes.ReplayReceipt]("POST /v1/visits/replay")

	_ = public.Add(PostVisit, PostReplay)
)
