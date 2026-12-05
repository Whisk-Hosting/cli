package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	ConnectInfo   = New[None, apitypes.ConnectInfo]("GET /v1/connect")
	ConnectDecide = New[apitypes.ConnectRequest, apitypes.ConnectDecision]("POST /v1/connect")

	_ = public.Add(ConnectInfo, ConnectDecide)
)
