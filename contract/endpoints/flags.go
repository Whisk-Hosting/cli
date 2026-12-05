package endpoints

import "github.com/whisk-run/contract/apitypes"

var (
	AppFlags     = New[None, apitypes.AppFlagList]("GET /v1/orgs/{org}/apps/{app}/flags")
	SetAppFlag   = New[apitypes.AppFlagRequest, apitypes.AppFlag]("PUT /v1/orgs/{org}/apps/{app}/flags/{name}")
	AppFlagsOn   = New[FlagsOnQuery, apitypes.FlagsOn]("GET /v1/orgs/{org}/apps/{app}/flags/on")
	VisitorFlags = New[None, apitypes.VisitorFlags]("GET /v1/flags/visitors")

	_ = public.Add(AppFlags, SetAppFlag, AppFlagsOn, VisitorFlags)
)

type FlagsOnQuery struct {
	User string `query:"user"`
}
