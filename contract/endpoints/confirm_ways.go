package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

// The rest of confirming it's you in place (CONTROL-PLANE.md §4.2): the ways a person has, and a
// passkey or a password beside the emailed code.
var (
	ConfirmWays          = New[apitypes.ConfirmWaysQuery, apitypes.ConfirmWays]("GET /v1/me/confirm/ways")
	ConfirmWithPassword  = New[apitypes.ConfirmPasswordRequest, apitypes.Confirmed]("POST /v1/me/confirm/password")
	ConfirmPasskeyBegin  = New[apitypes.ConfirmPasskeyStartRequest, apitypes.ConfirmPasskeyStart]("POST /v1/me/confirm/passkey/begin")
	ConfirmPasskeyFinish = New[apitypes.ConfirmPasskeyRequest, apitypes.Confirmed]("POST /v1/me/confirm/passkey/finish")

	_ = public.Add(ConfirmWays, ConfirmWithPassword, ConfirmPasskeyBegin, ConfirmPasskeyFinish)
)
