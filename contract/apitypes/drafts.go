package apitypes

import "time"

type DraftInfo struct {
	Name      string    `json:"name"`
	Business  string    `json:"business"`
	App       string    `json:"app"`
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
	Orgs      []Org     `json:"orgs"`
}

type DraftClaimRequest struct {
	Access AccessChoice `json:"access"`
}

type DraftClaim struct {
	Org  string `json:"org"`
	Move string `json:"move"`
	Made *Org   `json:"made,omitempty"`
}

var _ = more.addWire(DraftInfo{}, DraftClaimRequest{}, DraftClaim{})
