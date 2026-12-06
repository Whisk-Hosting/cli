package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	OrgVisits = New[OrgVisitsQuery, apitypes.OrgVisits]("GET /v1/orgs/{org}/visits")

	_ = public.Add(OrgVisits)
)

type OrgVisitsQuery struct {
	From string `query:"from"`
	TZ   string `query:"tz"`
	App  string `query:"app"`
}
