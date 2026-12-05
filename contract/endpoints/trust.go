package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	GetTrust = New[None, apitypes.Trust]("GET /v1/orgs/{org}/trust")

	_ = public.Add(GetTrust)
)
