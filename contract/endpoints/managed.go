package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	ListManaged     = New[None, apitypes.Managed]("GET /v1/orgs/{org}/managed")
	AddManaged      = New[apitypes.ManagedAddRequest, apitypes.App]("POST /v1/orgs/{org}/managed")
	UpdateFork      = New[None, apitypes.ForkUpdate]("POST /v1/orgs/{org}/apps/{app}/fork/update")
	SetForkChannel  = New[apitypes.ForkChannelRequest, apitypes.App]("PUT /v1/orgs/{org}/apps/{app}/fork/channel")
	ForkChanges     = New[None, apitypes.ForkChanges]("GET /v1/orgs/{org}/apps/{app}/fork/changes")
	SuggestChange   = New[apitypes.ForkSuggestRequest, apitypes.ForkSuggestion]("POST /v1/orgs/{org}/apps/{app}/fork/suggestions")
	ForkSuggestions = New[None, apitypes.ForkSuggestions]("GET /v1/orgs/{org}/apps/{app}/fork/suggestions")

	_ = public.Add(ListManaged, AddManaged, UpdateFork, SetForkChannel, ForkChanges, SuggestChange, ForkSuggestions)
)
