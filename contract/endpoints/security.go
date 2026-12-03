package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

// Sign-in and security (CONTROL-PLANE.md §4.1): the signed-in person's own ways in. Each change
// answers how they sign in afterwards.
var (
	MySecurity        = New[None, apitypes.MySecurity]("GET /v1/me/security")
	AddPasskeyBegin   = New[None, apitypes.PasskeyAddStart]("POST /v1/me/passkeys/begin")
	AddPasskey        = New[apitypes.PasskeyAddRequest, apitypes.MySecurity]("POST /v1/me/passkeys/finish")
	RenamePasskey     = New[apitypes.RenamePasskeyRequest, apitypes.MySecurity]("POST /v1/me/passkeys/{id}/name")
	RemovePasskey     = New[None, apitypes.MySecurity]("DELETE /v1/me/passkeys/{id}")
	SetPassword       = New[apitypes.SetPasswordRequest, apitypes.MySecurity]("PUT /v1/me/password")
	RemovePassword    = New[None, apitypes.MySecurity]("DELETE /v1/me/password")
	StartApp          = New[None, apitypes.AppSetup]("POST /v1/me/app")
	FinishApp         = New[apitypes.AppCodeRequest, apitypes.MySecurity]("POST /v1/me/app/code")
	RemoveApp         = New[None, apitypes.MySecurity]("DELETE /v1/me/app")
	MakeRecoveryCodes = New[None, apitypes.RecoveryCodes]("POST /v1/me/recovery-codes")
	CancelRecovery    = New[None, apitypes.MySecurity]("DELETE /v1/me/recovery")
	ConfirmWithApp    = New[apitypes.AppCodeRequest, apitypes.Confirmed]("POST /v1/me/confirm/app")

	_ = public.Add(MySecurity, AddPasskeyBegin, AddPasskey, RenamePasskey, RemovePasskey, SetPassword, RemovePassword,
		StartApp, FinishApp, RemoveApp, MakeRecoveryCodes, CancelRecovery, ConfirmWithApp)
)
