package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	GetAppMemory = New[GetAppMemoryQuery, apitypes.AppMemoryHistory]("GET /v1/orgs/{org}/apps/{app}/memory")

	_ = public.Add(GetAppMemory)
)

type GetAppMemoryQuery struct {
	Since string `query:"since"`
}
