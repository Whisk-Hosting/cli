package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	OwnFeedback  = New[OwnFeedbackQuery, apitypes.OwnFeedbackPage]("GET /v1/feedback")
	ShowFeedback = New[None, apitypes.OwnFeedback]("GET /v1/feedback/{id}")
	PostFeedback = New[apitypes.FeedbackInput, apitypes.FeedbackReceipt]("POST /v1/feedback")

	_ = public.Add(OwnFeedback, ShowFeedback, PostFeedback)
)

type OwnFeedbackQuery struct {
	Cursor string `query:"cursor"`
	Kind   string `query:"kind"`
	Limit  int    `query:"limit"`
	Org    string `query:"org"`
	Status string `query:"status"`
}
