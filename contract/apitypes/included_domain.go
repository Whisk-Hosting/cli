package apitypes

import "time"

type BoughtDomainStatus string

const (
	BoughtRegistering  BoughtDomainStatus = "registering"
	BoughtRegistered   BoughtDomainStatus = "registered"
	BoughtFailed       BoughtDomainStatus = "failed"
	BoughtTransferring BoughtDomainStatus = "transferring"
	BoughtLapsed       BoughtDomainStatus = "lapsed"
	BoughtTransferred  BoughtDomainStatus = "transferred"
	BoughtExpired      BoughtDomainStatus = "expired"
)

type BoughtDomain struct {
	ID              string             `json:"id"`
	Domain          string             `json:"domain"`
	Status          BoughtDomainStatus `json:"status"`
	ExpiresAt       *time.Time         `json:"expires_at,omitempty"`
	TransferFrom    time.Time          `json:"transfer_from"`
	TransferAskedAt *time.Time         `json:"transfer_asked_at,omitempty"`
	CreatedAt       time.Time          `json:"created_at"`
}

type IncludedDomain struct {
	Included bool          `json:"included"`
	MayBuy   bool          `json:"may_buy"`
	Domain   *BoughtDomain `json:"domain,omitempty"`
}

type DomainOffers struct {
	Names []string `json:"names"`
}

type DomainOffersQuery struct {
	Name string `query:"name"`
}

type BuyDomainRequest struct {
	Domain string `json:"domain"`
}

var (
	_ = more.addWire(IncludedDomain{}, BoughtDomain{}, DomainOffers{}, DomainOffersQuery{}, BuyDomainRequest{})
	_ = more.addEnum(enumOf("BoughtDomainStatus", "BOUGHT_DOMAIN_STATUSES", BoughtRegistering, BoughtRegistered, BoughtFailed,
		BoughtTransferring, BoughtLapsed, BoughtTransferred, BoughtExpired))
)
