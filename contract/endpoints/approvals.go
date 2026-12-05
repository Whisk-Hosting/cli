package endpoints

import (
	"github.com/whisk-run/contract/apitypes"
)

var (
	ListAppApprovals = New[ListAppApprovalsQuery, apitypes.List[apitypes.Approval]]("GET /v1/orgs/{org}/apps/{app}/approvals")
	ListOrgApprovals = New[ListOrgApprovalsQuery, apitypes.List[apitypes.Approval]]("GET /v1/orgs/{org}/approvals")
	GetApproval      = New[None, apitypes.Approval]("GET /v1/approvals/{id}")
	DecideApproval   = New[apitypes.DecideApprovalRequest, apitypes.Approval]("POST /v1/approvals/{id}")

	_ = public.Add(ListAppApprovals, ListOrgApprovals, GetApproval, DecideApproval)
)

type ListAppApprovalsQuery struct {
	Status string `query:"status"`
}

type ListOrgApprovalsQuery struct {
	Status string `query:"status"`
}
