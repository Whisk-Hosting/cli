package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	ListProposedSecrets = New[None, apitypes.Page[apitypes.ProposedSecret]]("GET /v1/orgs/{org}/apps/{app}/proposed-secrets")
	GetProposedSecret   = New[None, apitypes.ProposedSecret]("GET /v1/orgs/{org}/apps/{app}/proposed-secrets/{name}")
	ProposeSecret       = New[apitypes.ProposeSecretRequest, apitypes.ProposedSecret]("PUT /v1/orgs/{org}/apps/{app}/proposed-secrets/{name}")
	WithdrawSecret      = New[None, apitypes.ProposedSecretWithdrawn]("DELETE /v1/orgs/{org}/apps/{app}/proposed-secrets/{name}")

	_ = public.Add(ListProposedSecrets, GetProposedSecret, ProposeSecret, WithdrawSecret)
)
