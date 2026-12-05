package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

// The routes of the domain a plan includes (CONTROL-PLANE.md §6.11, "A domain with the plan").
var (
	GetIncludedDomain = New[None, apitypes.IncludedDomain]("GET /v1/orgs/{org}/included-domain")
	GetDomainOffers   = New[apitypes.DomainOffersQuery, apitypes.DomainOffers]("GET /v1/orgs/{org}/included-domain/offers")
	BuyDomain         = New[apitypes.BuyDomainRequest, apitypes.IncludedDomain]("POST /v1/orgs/{org}/included-domain")
	TransferDomainOut = New[None, apitypes.IncludedDomain]("POST /v1/orgs/{org}/included-domain/transfer-out")

	_ = public.Add(GetIncludedDomain, GetDomainOffers, BuyDomain, TransferDomainOut)
)
