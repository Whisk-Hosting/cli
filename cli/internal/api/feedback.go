package api

import (
	"context"

	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
)

type FeedbackInput = apitypes.FeedbackInput

type FeedbackReceipt = apitypes.FeedbackReceipt

type OwnFeedback = apitypes.OwnFeedback

type OwnFeedbackPage = apitypes.OwnFeedbackPage

type FeedbackQuery struct {
	Status string
	Kind   string
	Org    string
	Cursor string
	Limit  int
}

func (c *Client) SendFeedback(ctx context.Context, in FeedbackInput) (FeedbackReceipt, error) {
	return Send(ctx, c, endpoints.PostFeedback, in)
}

func (c *Client) ListOwnFeedback(ctx context.Context, q FeedbackQuery) (OwnFeedbackPage, error) {
	return Send(ctx, c, endpoints.OwnFeedback, endpoints.OwnFeedbackQuery{Status: q.Status, Kind: q.Kind, Org: q.Org, Cursor: q.Cursor, Limit: max(q.Limit, 0)})
}
