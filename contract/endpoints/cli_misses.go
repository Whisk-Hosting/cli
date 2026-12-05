package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	PostCLIMiss = New[apitypes.CLIMiss, apitypes.CLIMissReceipt]("POST /v1/cli/misses")

	_ = public.Add(PostCLIMiss)
)
