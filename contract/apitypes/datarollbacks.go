package apitypes

import "time"

type DataRollbackState string

const (
	DataRollbackWaiting   DataRollbackState = "waiting"
	DataRollbackHeld      DataRollbackState = "held"
	DataRollbackRestored  DataRollbackState = "restored"
	DataRollbackGivenBack DataRollbackState = "given_back"
	DataRollbackUnchanged DataRollbackState = "unchanged"
)

type DataRollback struct {
	State      DataRollbackState `json:"state"`
	FromDeploy string            `json:"from_deploy"`
	PointAt    time.Time         `json:"point_at"`
	Instant    bool              `json:"instant"`
	Aside      string            `json:"aside,omitempty"`
	KeptUntil  *time.Time        `json:"kept_until,omitempty"`
	StartedAt  time.Time         `json:"started_at"`
	EndedAt    *time.Time        `json:"ended_at,omitempty"`
}

type RollbackWithDataRequest struct {
	Environment string `json:"environment,omitempty"`
}
