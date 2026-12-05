package api

import (
	"context"

	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
)

type (
	Managed            = apitypes.Managed
	ManagedProduct     = apitypes.ManagedProduct
	ManagedAddRequest  = apitypes.ManagedAddRequest
	AppManaged         = apitypes.AppManaged
	ManagedRelease     = apitypes.ManagedRelease
	AppFork            = apitypes.AppFork
	ForkUpdate         = apitypes.ForkUpdate
	ForkChannelRequest = apitypes.ForkChannelRequest
	ForkSuggestion     = apitypes.ForkSuggestion
	ForkSuggestions    = apitypes.ForkSuggestions
)

const ProductForks = apitypes.ProductForks

func (c *Client) SetManagedSettings(ctx context.Context, org, app string, settings map[string]string) (App, error) {
	return Send(ctx, c, endpoints.SetManagedSettings, apitypes.ManagedSettingsRequest{Settings: settings}, org, app)
}

func (c *Client) LinkManaged(ctx context.Context, org, app, role, appID string) (App, error) {
	return Send(ctx, c, endpoints.PutLink, apitypes.LinkRequest{App: appID}, org, app, role)
}

func (c *Client) SetPaused(ctx context.Context, org, app string, paused bool) (App, error) {
	if paused {
		return Call(ctx, c, endpoints.PauseApp, org, app)
	}
	return Call(ctx, c, endpoints.ResumeApp, org, app)
}
