package apitypes

import (
	"encoding/json"
	"time"
)

type AppCDNRequest struct {
	On bool `json:"on"`
}

type SleepRequest struct {
	Environment string `json:"environment"`
}

type AppEmailDomainRequest struct {
	Domain string `json:"domain"`
}

type DomainRedirectRequest struct {
	To string `json:"to"`
}

type MainAddressRequest struct {
	Hostname string `json:"hostname"`
}

type RestoreJSON struct {
	ID               string          `json:"id"`
	Environment      string          `json:"environment"`
	At               *time.Time      `json:"at,omitempty"`
	Import           string          `json:"import,omitempty"`
	Before           string          `json:"before,omitempty"`
	Swap             bool            `json:"swap"`
	Status           string          `json:"status"`
	TargetDatabase   string          `json:"target_database,omitempty"`
	PreviousDatabase string          `json:"previous_database,omitempty"`
	Error            json.RawMessage `json:"error,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	StartedAt        *time.Time      `json:"started_at,omitempty"`
	FinishedAt       *time.Time      `json:"finished_at,omitempty"`
	DiscardedAt      *time.Time      `json:"discarded_at,omitempty"`
	KeptUntil        *time.Time      `json:"kept_until,omitempty"`
}

type VisitReceipt struct {
	Counted bool     `json:"counted"`
	Flags   []string `json:"flags"`
	Reason  string   `json:"reason,omitempty"`
}

var _ = more.addWire(AppCDNRequest{}, SleepRequest{}, AppEmailDomainRequest{}, DomainRedirectRequest{}, MainAddressRequest{}, RestoreJSON{}, VisitReceipt{})
