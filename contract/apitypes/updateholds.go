package apitypes

import "time"

type UpdateHoldState string

const (
	UpdateHoldHeld      UpdateHoldState = "held"
	UpdateHoldSwitched  UpdateHoldState = "switched"
	UpdateHoldPutBack   UpdateHoldState = "put_back"
	UpdateHoldUnchanged UpdateHoldState = "unchanged"
	UpdateHoldReleased  UpdateHoldState = "released"
)

type UpdateHold struct {
	State     UpdateHoldState `json:"state"`
	PointAt   *time.Time      `json:"point_at,omitempty"`
	StartedAt time.Time       `json:"started_at"`
	EndedAt   *time.Time      `json:"ended_at,omitempty"`
}
