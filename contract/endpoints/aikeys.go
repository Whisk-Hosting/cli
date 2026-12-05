package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	ReleaseSecretHold = New[ReleaseSecretHoldQuery, apitypes.Secret]("DELETE /v1/orgs/{org}/secrets/{name}/hold")

	_ = public.Add(ReleaseSecretHold)
)

type ReleaseSecretHoldQuery struct {
	App string `query:"app"`
}
