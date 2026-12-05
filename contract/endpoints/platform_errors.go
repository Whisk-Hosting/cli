package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	PostClientError = New[apitypes.ClientErrorReport, apitypes.ClientErrorReceipt]("POST /v1/client-errors")

	_ = public.Add(PostClientError)
)
