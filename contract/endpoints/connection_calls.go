package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

// CallConnection makes one call through an app's connection, as its production deploy would.
var CallConnection = New[apitypes.ConnectionCallRequest, apitypes.ConnectionCallResult]("POST /v1/orgs/{org}/apps/{app}/connections/{name}/call")

var _ = public.Add(CallConnection)
