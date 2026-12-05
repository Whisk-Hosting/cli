package apitypes

import (
	"time"

	werrors "github.com/whisk-run/contract/errors"
)

type AppMoveStatus string

const (
	AppMoveQueued    AppMoveStatus = "queued"
	AppMoveRunning   AppMoveStatus = "running"
	AppMoveDone      AppMoveStatus = "done"
	AppMoveFailed    AppMoveStatus = "failed"
	AppMoveCancelled AppMoveStatus = "cancelled"
)

type AppMoveStep string

const (
	MoveStepApp      AppMoveStep = "app"
	MoveStepSecrets  AppMoveStep = "secrets"
	MoveStepCode     AppMoveStep = "code"
	MoveStepFiles    AppMoveStep = "files"
	MoveStepDatabase AppMoveStep = "database"
	MoveStepSwitch   AppMoveStep = "switch"
	MoveStepDone     AppMoveStep = "done"
)

type AppMove struct {
	ID         string            `json:"id"`
	From       string            `json:"from"`
	App        string            `json:"app"`
	AppID      string            `json:"app_id"`
	OldURL     string            `json:"old_url"`
	To         string            `json:"to"`
	ToName     string            `json:"to_name"`
	NewApp     string            `json:"new_app,omitempty"`
	URL        string            `json:"url,omitempty"`
	MadeBy     string            `json:"made_by"`
	Status     AppMoveStatus     `json:"status"`
	Step       AppMoveStep       `json:"step"`
	Error      *werrors.Detail   `json:"error,omitempty"`
	SecretsURL string            `json:"secrets_url,omitempty"`
	Files      *AppMoveFiles     `json:"files,omitempty"`
	Steps      []AppMoveStepTime `json:"steps,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	DoneAt     *time.Time        `json:"done_at,omitempty"`
}

type AppMoveFiles struct {
	Total       int64  `json:"total"`
	Done        int64  `json:"done"`
	BytesTotal  int64  `json:"bytes_total"`
	BytesDone   int64  `json:"bytes_done"`
	SecondsLeft *int64 `json:"seconds_left,omitempty"`
}

type AppMoveStepTime struct {
	Step      AppMoveStep `json:"step"`
	StartedAt time.Time   `json:"started_at"`
	EndedAt   *time.Time  `json:"ended_at,omitempty"`
}

type AppMoveRequest struct {
	ToOrg string `json:"to_org"`
}

type AppMoveTarget struct {
	Org     string          `json:"org"`
	Name    string          `json:"name"`
	App     string          `json:"app"`
	URL     string          `json:"url"`
	Refusal *werrors.Detail `json:"refusal,omitempty"`
	Waits   *werrors.Detail `json:"waits,omitempty"`
}

type AppMoveTargets struct {
	Items []AppMoveTarget `json:"items"`
}

var (
	_ = more.addWire(AppMove{}, AppMoveFiles{}, AppMoveStepTime{}, AppMoveRequest{}, AppMoveTarget{}, AppMoveTargets{})
	_ = more.addEnum(enumOf("AppMoveStatus", "APP_MOVE_STATUSES", AppMoveQueued, AppMoveRunning, AppMoveDone, AppMoveFailed, AppMoveCancelled))
	_ = more.addEnum(enumOf("AppMoveStep", "APP_MOVE_STEPS", MoveStepApp, MoveStepSecrets, MoveStepCode, MoveStepFiles, MoveStepDatabase, MoveStepSwitch, MoveStepDone))
)
