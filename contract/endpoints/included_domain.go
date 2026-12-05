package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	GetIncludedDomain = New[None, apitypes.IncludedDomain]("GET /v1/orgs/{org}/included-domain")
	GetDomainOffers   = New[apitypes.DomainOffersQuery, apitypes.DomainOffers]("GET /v1/orgs/{org}/included-domain/offers")
	BuyDomain         = New[apitypes.BuyDomainRequest, apitypes.IncludedDomain]("POST /v1/orgs/{org}/included-domain")
	TransferDomainOut = New[None, apitypes.IncludedDomain]("POST /v1/orgs/{org}/included-domain/transfer-out")

	_ = public.Add(GetIncludedDomain, GetDomainOffers, BuyDomain, TransferDomainOut)
)
