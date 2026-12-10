package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	DraftInfo  = New[None, apitypes.DraftInfo]("GET /v1/drafts/{code}")
	ClaimDraft = New[apitypes.DraftClaimRequest, apitypes.DraftClaim]("POST /v1/drafts/{code}/claim")

	_ = public.Add(DraftInfo, ClaimDraft)
)
