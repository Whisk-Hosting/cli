package api

import (
	"context"

	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
)

type CDNHostname = apitypes.CdnHostname

type CDN = apitypes.AppCdn

type CDNPurge = apitypes.CdnPurge

func (c *Client) PurgeCDN(ctx context.Context, org, app string, paths []string) (CDNPurge, error) {
	if paths == nil {
		paths = []string{}
	}
	return Send(ctx, c, endpoints.PurgeAppCDN, apitypes.CdnPurgeRequest{Paths: paths}, org, app)
}
