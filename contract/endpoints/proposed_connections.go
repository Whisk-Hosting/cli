package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	ListProposedConnections = New[None, apitypes.Page[apitypes.ProposedConnection]]("GET /v1/orgs/{org}/apps/{app}/proposed-connections")
	GetProposedConnection   = New[None, apitypes.ProposedConnection]("GET /v1/orgs/{org}/apps/{app}/proposed-connections/{name}")
	ProposeConnection       = New[apitypes.ProposeConnectionRequest, apitypes.ProposedConnection]("PUT /v1/orgs/{org}/apps/{app}/proposed-connections/{name}")
	WithdrawConnection      = New[None, apitypes.ProposalWithdrawn]("DELETE /v1/orgs/{org}/apps/{app}/proposed-connections/{name}")

	_ = public.Add(ListProposedConnections, GetProposedConnection, ProposeConnection, WithdrawConnection)
)
