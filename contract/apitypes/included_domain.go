package apitypes

import "time"

// BoughtDomainStatus is where the domain a plan includes is at (CONTROL-PLANE.md §6.11, "A domain
// with the plan").
type BoughtDomainStatus string

// The statuses.
const (
	BoughtRegistering  BoughtDomainStatus = "registering"
	BoughtRegistered   BoughtDomainStatus = "registered"
	BoughtFailed       BoughtDomainStatus = "failed"
	BoughtTransferring BoughtDomainStatus = "transferring"
	BoughtLapsed       BoughtDomainStatus = "lapsed"
	BoughtTransferred  BoughtDomainStatus = "transferred"
	BoughtExpired      BoughtDomainStatus = "expired"
)

// BoughtDomain is a domain Whisk registered for the business. TransferFrom is when it may first
// move to another registrar; ExpiresAt is when it renews, or ends when it is lapsed.
type BoughtDomain struct {
	ID              string             `json:"id"`
	Domain          string             `json:"domain"`
	Status          BoughtDomainStatus `json:"status"`
	ExpiresAt       *time.Time         `json:"expires_at,omitempty"`
	TransferFrom    time.Time          `json:"transfer_from"`
	TransferAskedAt *time.Time         `json:"transfer_asked_at,omitempty"`
	CreatedAt       time.Time          `json:"created_at"`
}

// IncludedDomain is the domain the business's plan includes: whether the plan includes one,
// whether the business may pick one now, and the one it holds or last tried.
type IncludedDomain struct {
	Included bool          `json:"included"`
	MayBuy   bool          `json:"may_buy"`
	Domain   *BoughtDomain `json:"domain,omitempty"`
}

// DomainOffers are .com names the business may pick, each free to register now.
type DomainOffers struct {
	Names []string `json:"names"`
}

// DomainOffersQuery is GET /v1/orgs/{org}/included-domain/offers?name=: a name of the business's
// own to check first.
type DomainOffersQuery struct {
	Name string `query:"name"`
}

// BuyDomainRequest picks a name; .com is added when it is left off.
type BuyDomainRequest struct {
	Domain string `json:"domain"`
}

var (
	_ = more.addWire(IncludedDomain{}, BoughtDomain{}, DomainOffers{}, DomainOffersQuery{}, BuyDomainRequest{})
	_ = more.addEnum(enumOf("BoughtDomainStatus", "BOUGHT_DOMAIN_STATUSES", BoughtRegistering, BoughtRegistered, BoughtFailed,
		BoughtTransferring, BoughtLapsed, BoughtTransferred, BoughtExpired))
)
