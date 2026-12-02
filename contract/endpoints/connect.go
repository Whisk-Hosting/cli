package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

// The routes a chat assistant's connection is approved through (CONTROL-PLANE.md §4.7): the
// auth host sends the person to the dashboard's screen for choosing businesses, which reads and
// answers the authorization request here.
var (
	ConnectInfo   = New[None, apitypes.ConnectInfo]("GET /v1/connect")
	ConnectDecide = New[apitypes.ConnectRequest, apitypes.ConnectDecision]("POST /v1/connect")

	_ = public.Add(ConnectInfo, ConnectDecide)
)
