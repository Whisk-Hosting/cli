package apitypes

import (
	"time"

	"github.com/whisk-run/contract/connect"
)

type ProposeConnectionRequest struct {
	URL        string              `json:"url"`
	Pin        string              `json:"pin,omitempty"`
	Auth       connect.Auth        `json:"auth"`
	Operations []connect.Operation `json:"operations"`
	AI         *connect.AI         `json:"ai,omitempty"`
}

func (r ProposeConnectionRequest) Connection() connect.Connection {
	return connect.Connection{URL: r.URL, Pin: r.Pin, Auth: r.Auth, Operations: r.Operations, AI: r.AI}
}

type ProposalState string

const (
	ProposalWaiting      ProposalState = "waiting"
	ProposalSignInNeeded ProposalState = "sign_in_needed"
	ProposalGranted      ProposalState = "granted"
	ProposalPaused       ProposalState = "paused"
	ProposalRevoked      ProposalState = "revoked"
)

type ProposedConnection struct {
	Name       string          `json:"name"`
	Hash       string          `json:"hash"`
	URL        string          `json:"url"`
	State      ProposalState   `json:"state"`
	Previews   ProposalState   `json:"previews"`
	Unset      []string        `json:"unset"`
	GrantURL   string          `json:"grant_url"`
	Summary    connect.Summary `json:"summary"`
	ProposedAt time.Time       `json:"proposed_at"`
}

type ProposalWithdrawn struct {
	Name    string   `json:"name"`
	Revoked int      `json:"revoked"`
	Deleted []string `json:"deleted"`
}

var (
	_ = more.addWire(ProposeConnectionRequest{}, ProposedConnection{}, ProposalWithdrawn{},
		named{"ConnectionAuth", connect.Auth{}}, named{"ConnectionTokenStep", connect.TokenStep{}}, named{"ConnectionRevokeStep", connect.RevokeStep{}},
		named{"ConnectionLogoutStep", connect.LogoutStep{}}, named{"ConnectionSignInRecipe", connect.SignIn{}}, named{"ConnectionAIRecipe", connect.AI{}},
		named{"ConnectionCostPart", connect.CostPart{}})
	_ = more.addEnum(enumOf("ProposalState", "PROPOSAL_STATES", ProposalWaiting, ProposalSignInNeeded, ProposalGranted, ProposalPaused, ProposalRevoked))
)
