package apitypes

import (
	"encoding/json"
	"time"

	werrors "github.com/whisk-run/contract/errors"
	"github.com/whisk-run/contract/graph"
)

type List[T any] struct {
	Items []T `json:"items"`
}

type Run struct {
	ID          string          `json:"id"`
	App         string          `json:"app,omitempty"`
	AppID       string          `json:"app_id,omitempty"`
	Function    string          `json:"function"`
	Status      string          `json:"status"`
	Trigger     string          `json:"trigger,omitempty"`
	Manual      bool            `json:"manual,omitempty"`
	Steps       []string        `json:"steps"`
	StepDetails []RunStep       `json:"step_details,omitempty"`
	EventID     string          `json:"event_id,omitempty"`
	QueuedAt    *time.Time      `json:"queued_at,omitempty"`
	StartedAt   *time.Time      `json:"started_at,omitempty"`
	EndedAt     *time.Time      `json:"ended_at,omitempty"`
	DurationMS  int64           `json:"duration_ms,omitempty"`
	Output      any             `json:"output,omitempty"`
	Error       *werrors.Detail `json:"error,omitempty"`
	Attempts    int             `json:"attempts,omitempty"`
	Parked      *Parked         `json:"parked,omitempty"`
	RerunRunID  string          `json:"rerun_run_id,omitempty"`
	RerunOf     string          `json:"rerun_of,omitempty"`
}

type RunStep struct {
	Name            string          `json:"name"`
	Status          string          `json:"status"`
	StartedAt       *time.Time      `json:"started_at,omitempty"`
	EndedAt         *time.Time      `json:"ended_at,omitempty"`
	DurationMS      int64           `json:"duration_ms,omitempty"`
	Retries         int             `json:"retries"`
	Input           json.RawMessage `json:"input,omitempty"`
	Output          json.RawMessage `json:"output,omitempty"`
	InputTruncated  bool            `json:"input_truncated,omitempty"`
	OutputTruncated bool            `json:"output_truncated,omitempty"`
	Error           *werrors.Detail `json:"error,omitempty"`
}

type Parked struct {
	Guard   string `json:"guard"`
	Message string `json:"message"`
	Fix     string `json:"fix"`
}

type RunsHold struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Fix        string `json:"fix"`
	HeldEvents int    `json:"held_events"`
}

type RunList struct {
	Items      []Run      `json:"items"`
	NextCursor string     `json:"next_cursor"`
	Total      int64      `json:"total"`
	Hold       *RunsHold  `json:"hold,omitempty"`
	AsOf       *time.Time `json:"as_of,omitempty"`
}

type WorkflowFunction struct {
	Name     string    `json:"name"`
	Triggers []Trigger `json:"triggers"`
	Declared []string  `json:"declared_steps"`
	Observed []string  `json:"observed_steps"`
	Drift    Drift     `json:"drift"`
	Ran      bool      `json:"ran"`
}

type Trigger struct {
	Event   string     `json:"event,omitempty"`
	Cron    string     `json:"cron,omitempty"`
	RunsAs  string     `json:"runs_as,omitempty"`
	TZ      string     `json:"tz,omitempty"`
	NextRun *time.Time `json:"next_run,omitempty"`
}

type Drift struct {
	Unexpected []string `json:"unexpected"`
	NeverRan   []string `json:"never_ran"`
}

type FunctionGraph struct {
	Function WorkflowFunction `json:"function"`
	Paths    [][]string       `json:"paths"`
	Graph    *graph.Graph     `json:"graph,omitempty"`
}

type ApprovalStatus string

const (
	ApprovalPending  ApprovalStatus = "pending"
	ApprovalApproved ApprovalStatus = "approved"
	ApprovalRejected ApprovalStatus = "rejected"
	ApprovalExpired  ApprovalStatus = "expired"
)

type Approval struct {
	ID        string          `json:"id"`
	Org       string          `json:"org"`
	App       string          `json:"app"`
	AppID     string          `json:"app_id"`
	RunID     string          `json:"run_id"`
	To        string          `json:"to"`
	Title     string          `json:"title"`
	Body      string          `json:"body"`
	Data      json.RawMessage `json:"data,omitempty"`
	Status    ApprovalStatus  `json:"status"`
	DecidedBy string          `json:"decided_by,omitempty"`
	DecidedAt *time.Time      `json:"decided_at,omitempty"`
	Note      string          `json:"note,omitempty"`
	ExpiresAt time.Time       `json:"expires_at"`
	CreatedAt time.Time       `json:"created_at"`
	URL       string          `json:"url"`
}
