package api

import "github.com/whisk-run/contract/apitypes"

type Page[T any] = apitypes.Page[T]

type (
	DeviceCode          = apitypes.DeviceCode
	DeviceCodeRequest   = apitypes.DeviceCodeRequest
	DeviceToken         = apitypes.DeviceToken
	Org                 = apitypes.Org
	User                = apitypes.User
	Whoami              = apitypes.Whoami
	NotInLogin          = apitypes.NotInLogin
	WhoamiToken         = apitypes.WhoamiToken
	GitPassword         = apitypes.GitPassword
	App                 = apitypes.App
	AppProblem          = apitypes.AppProblem
	AppStart            = apitypes.AppStart
	AppMemory           = apitypes.AppMemory
	CreateAppRequest    = apitypes.CreateAppRequest
	Validation          = apitypes.Validation
	ValidationListing   = apitypes.ValidationListing
	ListingValues       = apitypes.ListingValues
	Phase               = apitypes.Phase
	Deploy              = apitypes.Deploy
	DeployEvent         = apitypes.DeployEvent
	Warning             = apitypes.Warning
	CreateDeployRequest = apitypes.CreateDeployRequest
	DataRollback        = apitypes.DataRollback
	RollbackWithData    = apitypes.RollbackWithDataRequest
)
