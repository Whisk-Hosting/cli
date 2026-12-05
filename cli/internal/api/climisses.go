package api

import (
	"context"

	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
)

type CLIMiss = apitypes.CLIMiss

func (c *Client) ReportCLIMiss(ctx context.Context, m CLIMiss) error {
	_, err := Send(ctx, c, endpoints.PostCLIMiss, m)
	return err
}
