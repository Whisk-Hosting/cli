package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	ListBuilds   = New[ListBuildsQuery, apitypes.Page[apitypes.Build]]("GET /v1/orgs/{org}/apps/{app}/builds")
	GetBuild     = New[None, apitypes.Build]("GET /v1/orgs/{org}/apps/{app}/builds/{id}")
	ListDeploys  = New[ListDeploysQuery, apitypes.Page[apitypes.Deploy]]("GET /v1/orgs/{org}/apps/{app}/deploys")
	GetDeploy    = New[None, apitypes.Deploy]("GET /v1/orgs/{org}/apps/{app}/deploys/{id}")
	CreateDeploy = New[apitypes.CreateDeployRequest, apitypes.Deploy]("POST /v1/orgs/{org}/apps/{app}/deploys")
	CancelDeploy = New[None, apitypes.Deploy]("POST /v1/orgs/{org}/apps/{app}/deploys/{id}/cancel")

	_ = public.Add(ListBuilds, GetBuild, ListDeploys, GetDeploy, CreateDeploy, CancelDeploy)
)

type ListBuildsQuery struct {
	Cursor string `query:"cursor"`
	Limit  int    `query:"limit"`
}

type ListDeploysQuery struct {
	Cursor string `query:"cursor"`
	Env    string `query:"env"`
	Limit  int    `query:"limit"`
}
