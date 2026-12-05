package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	PublicPricing = New[None, apitypes.Pricing]("GET /v1/pricing")

	_ = public.Add(PublicPricing)
)
