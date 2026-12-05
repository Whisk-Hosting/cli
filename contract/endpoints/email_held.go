package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

type HeldEmailsQuery struct {
	Env   string `query:"env"`
	Limit int    `query:"limit"`
}

var (
	ListHeldEmails = New[HeldEmailsQuery, apitypes.List[apitypes.HeldEmail]]("GET /v1/orgs/{org}/apps/{app}/email/held")
	GetHeldEmail   = New[None, apitypes.HeldEmail]("GET /v1/orgs/{org}/apps/{app}/email/held/{id}")

	_ = public.Add(ListHeldEmails, GetHeldEmail)
)
