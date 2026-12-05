package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	MakeAppActive = New[None, apitypes.App]("POST /v1/orgs/{org}/apps/{app}/active")

	_ = public.Add(MakeAppActive)
)
