package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	ConfirmCode     = New[apitypes.ConfirmCodeRequest, apitypes.ConfirmCode]("POST /v1/me/confirm/code")
	ConfirmWithCode = New[apitypes.ConfirmRequest, apitypes.Confirmed]("POST /v1/me/confirm")

	_ = public.Add(ConfirmCode, ConfirmWithCode)
)
