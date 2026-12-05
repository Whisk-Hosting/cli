package apitypes

import (
	"time"

	"github.com/whisk-run/contract/connect"
)

type GrantRef struct {
	Kind GrantKind `json:"kind"`
	Name string    `json:"name"`
	Hash string    `json:"hash,omitempty"`
}

type ApproveDeployRequest struct {
	Grants    []GrantRef                  `json:"grants"`
	Values    []KeyValue                  `json:"values,omitempty"`
	SpendCaps map[string]connect.SpendCap `json:"spend_caps,omitempty"`
}

type KeyValue struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type ApprovedDeploy struct {
	Approved []GrantRef `json:"approved"`
	Deploy   Deploy     `json:"deploy"`
}

type ConfirmCodeRequest struct {
	Again bool   `json:"again,omitempty"`
	For   string `json:"for,omitempty"`
}

type ConfirmCode struct {
	Flow  string `json:"flow"`
	Email string `json:"email"`
}

type ConfirmRequest struct {
	Flow string `json:"flow"`
	Code string `json:"code"`
	For  string `json:"for,omitempty"`
}

type Confirmed struct {
	ConfirmedUntil time.Time `json:"confirmed_until"`
}
