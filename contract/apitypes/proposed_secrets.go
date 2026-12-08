package apitypes

import "time"

type ProposeSecretRequest struct {
	Label string `json:"label"`
}

type ProposedSecret struct {
	Name       string    `json:"name"`
	Label      string    `json:"label"`
	Set        bool      `json:"set"`
	SetURL     string    `json:"set_url"`
	ProposedAt time.Time `json:"proposed_at"`
}

type ProposedSecretWithdrawn struct {
	Name string `json:"name"`
}

var _ = more.addWire(ProposeSecretRequest{}, ProposedSecret{}, ProposedSecretWithdrawn{})
