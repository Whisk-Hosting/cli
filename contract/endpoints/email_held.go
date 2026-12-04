package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

// HeldEmailsQuery narrows the held mail to one preview by its environment name.
type HeldEmailsQuery struct {
	Env   string `query:"env"`
	Limit int    `query:"limit"`
}

// The routes of a preview's held mail (CONTROL-PLANE.md §6.12 "Previews send to the team").
var (
	ListHeldEmails = New[HeldEmailsQuery, apitypes.List[apitypes.HeldEmail]]("GET /v1/orgs/{org}/apps/{app}/email/held")
	GetHeldEmail   = New[None, apitypes.HeldEmail]("GET /v1/orgs/{org}/apps/{app}/email/held/{id}")

	_ = public.Add(ListHeldEmails, GetHeldEmail)
)
